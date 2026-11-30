#pragma once

#include "GameEvent.hpp"

#include <chrono>
#include <cstdint>
#include <optional>
#include <string>

class Client;
class Game;

class RoundController
{
public:
    enum class Phase
    {
        Idle,
        AwaitingSetup,
        AwaitingStart,
        Playing,
        Finished
    };

    // An error here ends the session. A server rejection of an ordinary
    // player action is handled as a game event.
    using Error = std::optional<std::string>;

    Phase getPhase() const { return phase; }
    const std::optional<RoundResult>& getResult() const { return result; }
    const std::string& getNotice() const { return notice; }
    bool isWaitingForLobbyReset() const { return pendingReturn.has_value(); }

    Error handleEvent(const GameEvent& event, Client& client, Game& game);
    Error checkTimeout() const;

    Error move(Direction direction, Client& client, const Game& game);
    Error placeBomb(Client& client, const Game& game);
    Error requestReturnToLobby(Client& client, const Game& game);

private:
    using Clock = std::chrono::steady_clock;

    void enter(Phase next);
    bool canSendGameplayRequest(const Client& client, const Game& game) const;

    Error onPreparation(const MatchPreparationStarted& event, const Game& game);
    Error onSetup(const MatchSetupReceived& event, Client& client, Game& game);
    Error onEnd(const MatchEndedReceived& event, const Game& game);
    Error onReset(const LobbyResetReceived& event, Game& game);

    Phase phase = Phase::Idle;
    Clock::time_point enteredAt{};
    Clock::time_point returnRequestedAt{};

    std::optional<std::uint64_t> preparingRoundId;
    std::uint64_t nextRequestId = 1;
    std::optional<std::uint64_t> pendingReturn;
    std::optional<RoundResult> result;
    std::string notice;
};