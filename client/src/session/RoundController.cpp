#include "RoundController.hpp"

#include "IClient.hpp"
#include "Game.hpp"

#include <exception>

void RoundController::enter(Phase next)
{
    phase = next;
    enteredAt = Clock::now();
}

RoundController::Error RoundController::onPreparation(
    const MatchPreparationStarted& event, const Game& game)
{
    if (!game.lobby.hasJoinedLobby() || phase != Phase::Idle || event.roundId == 0)
        return "Received invalid match preparation.";

    result.reset();
    pendingReturn.reset();
    notice.clear();
    preparingRoundId = event.roundId;
    enter(Phase::AwaitingSetup);
    return {};
}

RoundController::Error RoundController::onSetup(
    const MatchSetupReceived& event, IClient& client, Game& game)
{
    if (phase != Phase::AwaitingSetup || preparingRoundId != event.roundId)
        return "Received setup for an unexpected round.";

    try
    {
        if (!game.world.prepareRound(event, game.lobby))
            return "Server sent an invalid match setup.";
    }
    catch (const std::exception&)
    {
        return "Could not prepare the round.";
    }

    nextRequestId = 1;
    client.matchReady(game.world.getRoundId());

    if (client.getConnectionState() == IClient::ConnectionState::Failed)
        return client.getError();

    enter(Phase::AwaitingStart);
    return {};
}

RoundController::Error RoundController::onEnd(
    const MatchEndedReceived& event, const Game& game)
{
    const auto& incoming = event.result;

    if (incoming.roundId == 0 || incoming.roundId != game.world.getRoundId())
        return {};

    if (phase == Phase::Finished)
        return {};

    if (phase != Phase::Playing)
        return "Received round results before gameplay started.";

    result = incoming;

    if (result->winnerId)
    {
        const auto id = *result->winnerId;
        const auto* winner = game.lobby.getMember(id);
        result->winnerName = winner && !winner->getName().empty()
            ? winner->getName()
            : "Player " + std::to_string(id);
    }

    pendingReturn.reset();
    notice.clear();
    enter(Phase::Finished);
    return {};
}

RoundController::Error RoundController::onReset(
    const LobbyResetReceived& event, Game& game)
{
    const auto expectedRound = preparingRoundId.value_or(game.world.getRoundId());
    if (expectedRound == 0 || event.roundId != expectedRound)
        return {};

    if (event.reason == LobbyResetReason::RoundFinished)
    {
        if (phase != Phase::Finished)
            return "Received a finished-round reset in an invalid phase.";

        notice = "Round finished. Ready up for the next round.";
    }
    else
    {
        if (phase != Phase::AwaitingSetup && phase != Phase::AwaitingStart)
            return "Received a preparation reset in an invalid phase.";

        notice = event.reason == LobbyResetReason::PreparationTimeout
            ? "Preparation timed out. Ready up to try again."
            : "Preparation cancelled because a player disconnected.";
    }

    game.resetRound();
    result.reset();
    pendingReturn.reset();
    preparingRoundId.reset();
    nextRequestId = 1;
    enter(Phase::Idle);
    return {};
}

RoundController::Error RoundController::handleEvent(
    const GameEvent& event, IClient& client, Game& game)
{
    if (const auto* preparation = std::get_if<MatchPreparationStarted>(&event))
        return onPreparation(*preparation, game);

    if (const auto* setup = std::get_if<MatchSetupReceived>(&event))
        return onSetup(*setup, client, game);

    if (const auto* start = std::get_if<MatchStarted>(&event))
    {
        if (phase != Phase::AwaitingStart ||
            preparingRoundId != start->roundId ||
            game.world.getRoundId() != start->roundId)
        {
            return "Received match start for an unprepared round.";
        }

        game.world.apply(*start);
        preparingRoundId.reset();
        enter(Phase::Playing);
        return {};
    }

    if (const auto* end = std::get_if<MatchEndedReceived>(&event))
        return onEnd(*end, game);

    if (const auto* reset = std::get_if<LobbyResetReceived>(&event))
        return onReset(*reset, game);

    if (const auto* rejected = std::get_if<ActionRejectedReceived>(&event))
    {
        if (phase == Phase::Finished &&
            rejected->roundId == game.world.getRoundId() &&
            pendingReturn == rejected->requestId)
        {
            pendingReturn.reset();
            notice = "Return request rejected. You can try again.";
        }

        if (phase == Phase::Playing || phase == Phase::Finished)
            game.world.apply(*rejected);

        return {};
    }

    // Remaining round events are movement, snapshots, and eliminations.
    if (phase == Phase::Playing)
    {
        if (const auto* moved = std::get_if<PlayerMoved>(&event))
            game.world.apply(*moved);
        else if (const auto* snapshot = std::get_if<WorldSnapshotReceived>(&event))
            game.world.apply(*snapshot);
        else if (const auto* eliminated = std::get_if<PlayerEliminatedReceived>(&event))
            game.world.apply(*eliminated);
    }

    return {};
}

bool RoundController::canSendGameplayRequest(
    const IClient& client, const Game& game) const
{
    const auto* player = game.world.getPlayer(game.lobby.getLocalPlayerId());

    return phase == Phase::Playing &&
           client.isConnected() &&
           player &&
           !player->eliminated;
}

RoundController::Error RoundController::move(
    Direction direction, IClient& client, const Game& game)
{
    if (!canSendGameplayRequest(client, game))
        return {};

    if (nextRequestId == 0)
        return "Gameplay request IDs exhausted.";

    client.move(direction, game.world.getRoundId(), nextRequestId++);
    return {};
}

RoundController::Error RoundController::placeBomb(IClient& client, const Game& game)
{
    if (!canSendGameplayRequest(client, game))
        return {};

    if (nextRequestId == 0)
        return "Gameplay request IDs exhausted.";

    client.placeBomb(game.world.getRoundId(), nextRequestId++);
    return {};
}

RoundController::Error RoundController::requestReturnToLobby(
    IClient& client, const Game& game)
{
    if (phase != Phase::Finished || !client.isConnected() ||
        !result || pendingReturn || !game.lobby.isLocalPlayerLeader())
    {
        return {};
    }

    if (nextRequestId == 0)
        return "Request IDs exhausted.";

    pendingReturn = nextRequestId++;
    returnRequestedAt = Clock::now();
    notice.clear();
    client.returnToLobby(result->roundId, *pendingReturn);

    if (client.getConnectionState() == IClient::ConnectionState::Failed)
        return client.getError();

    return {};
}

RoundController::Error RoundController::checkTimeout() const
{
    using namespace std::chrono_literals;
    const auto now = Clock::now();

    if (phase == Phase::AwaitingSetup && now - enteredAt >= 20s)
        return "Timed out waiting for the server's match setup.";

    if (phase == Phase::AwaitingStart && now - enteredAt >= 20s)
        return "Timed out waiting for the server to start the match.";

    if (phase == Phase::Finished && pendingReturn &&
        now - returnRequestedAt >= 10s)
    {
        return "Timed out waiting for the server to return to the lobby.";
    }

    return {};
}