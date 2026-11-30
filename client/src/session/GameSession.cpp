#include "GameSession.hpp"
#include "GameEvent.hpp"

#include <utility>
#include <exception>
#include <stdexcept>

GameSession::GameSession() = default;

void GameSession::enter(SessionPhase next)
{
    sessionPhase = next;
    stateEnteredAt = Clock::now();
}

GameSession::State GameSession::getState() const
{
    switch (sessionPhase)
    {
        case SessionPhase::Disconnected: return State::Disconnected;
        case SessionPhase::Connecting:   return State::Connecting;
        case SessionPhase::Joining:      return State::Joining;
        case SessionPhase::Failed:       return State::Failed;
        case SessionPhase::Joined:       break;
    }

    switch (round.getPhase())
    {
        case RoundController::Phase::Idle:          return State::Joined;
        case RoundController::Phase::AwaitingSetup: return State::PreparingMatch;
        case RoundController::Phase::AwaitingStart: return State::WaitingForMatchStart;
        case RoundController::Phase::Playing:       return State::Playing;
        case RoundController::Phase::Finished:      return State::Finished;
    }

    throw std::logic_error("Unknown round phase.");
}

void GameSession::connect(
    const std::string& address,
    std::uint16_t port,
    std::string playerName
)
{
    disconnect();

    localName = std::move(playerName);
    game = Game{localName};

    enter(SessionPhase::Connecting);

    client.connect(address, port);
}

void GameSession::disconnect()
{
    client.disconnect();
    round = RoundController{};
    game = Game{};
    localName.clear();
    errorMessage.clear();
    enter(SessionPhase::Disconnected);
}

bool GameSession::advanceConnection()
{
    const auto state = sessionPhase;

    if (state == SessionPhase::Disconnected || state == SessionPhase::Failed)
        return false;

    // Preserve the transport's specific error before checking isConnected().
    if (client.getConnectionState() == Client::ConnectionState::Failed)
    {
        fail(client.getError());
        return false;
    }

    if (state == SessionPhase::Connecting)
    {
        if (!client.isConnected())
        {
            if (Clock::now() - stateEnteredAt >= ConnectTimeout)
                fail("Connection timed out while connecting.");

            return false;
        }

        client.startReceiving();
        client.joinLobby(localName);

        if (client.getConnectionState() == Client::ConnectionState::Failed)
        {
            fail(client.getError());
            return false;
        }

        enter(SessionPhase::Joining);
        return true;
    }

    if (!client.isConnected())
    {
        fail("Server closed the connection.");
        return false;
    }

    return true;
}

namespace
{
    bool isLobbyEvent(const GameEvent& event)
    {
        return std::holds_alternative<LobbyJoined>(event) ||
               std::holds_alternative<LobbyLeaderChanged>(event) ||
               std::holds_alternative<PlayerJoined>(event) ||
               std::holds_alternative<PlayerLeft>(event) ||
               std::holds_alternative<PlayerReadyChanged>(event);
    }
}

void GameSession::update()
{
    client.poll();

    if (!advanceConnection())
        return;

    GameEvent event;
    while (client.receive(event))
    {
        if (isLobbyEvent(event))
        {
            // Membership updates also matter during a round and on results.
            game.handleEvent(event);

            if (sessionPhase == SessionPhase::Joining && game.hasJoinedLobby())
                enter(SessionPhase::Joined);

            if (sessionPhase == SessionPhase::Joined && !game.hasJoinedLobby())
            {
                fail("You are no longer in the game.");
                return;
            }
        }
        else if (auto error = round.handleEvent(event, client, game))
        {
            fail(std::move(*error));
            return;
        }
    }

    if (sessionPhase == SessionPhase::Joining &&
        Clock::now() - stateEnteredAt >= JoinTimeout)
    {
        fail("Timed out waiting for the server to accept the lobby join.");
        return;
    }

    if (auto error = round.checkTimeout())
        fail(std::move(*error));
}

void GameSession::setReady(bool ready)
{
    if (getState() == State::Joined)
        client.setReady(ready);
}

void GameSession::move(Direction direction)
{
    if (auto error = round.move(direction, client, game))
        fail(std::move(*error));
}


void GameSession::placeBomb()
{
    if (auto error = round.placeBomb(client, game))
        fail(std::move(*error));
}

void GameSession::requestGameStart()
{
    if (getState() == State::Joined && game.isLocalPlayerLeader())
        client.requestGameStart();
}

const std::string& GameSession::getError() const
{
    return errorMessage;
}

const Game& GameSession::getGame() const
{
    return game;
}

void GameSession::fail(std::string message)
{
    if (message.empty())
    {
        message = "Connection failed.";
    }

    disconnect();

    errorMessage = std::move(message);
    enter(SessionPhase::Failed);
}

Game::PresentationSubscription GameSession::observe(Game::PresentationCallback callback)
{
    return game.observe(std::move(callback));
}

const std::optional<RoundResult>& GameSession::getRoundResult() const
{
    return round.getResult();
}


const std::string& GameSession::getNotice() const
{
    return round.getNotice();
}

bool GameSession::isWaitingForLobbyReset() const
{
    return round.isWaitingForLobbyReset();
}

void GameSession::requestReturnToLobby()
{
    if (auto error = round.requestReturnToLobby(client, game))
        fail(std::move(*error));
}