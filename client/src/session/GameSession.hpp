#pragma once

#include "ClientProxy.hpp"
#include "Game.hpp"
#include "GameTypes.hpp"
#include "RoundController.hpp"

#include <chrono>
#include <cstdint>
#include <string>
#include <optional>

class GameSession
{
public:
    enum class State {
        Disconnected,
        Connecting,
        Joining,
        Joined,
        PreparingMatch,
        WaitingForMatchStart,
        Playing,
        Finished,
        Failed
    };

    GameSession();

    void connect(
        const std::string& address,
        std::uint16_t port,
        std::string playerName
    );

    void disconnect();
    void update();

    void setReady(bool ready);
    void move(Direction direction);
    void placeBomb();
    void requestGameStart();

    State getState() const;
    const std::string& getError() const;
    const Game& getGame() const;

    Game::PresentationSubscription observe(Game::PresentationCallback callback);

    const std::optional<RoundResult>& getRoundResult() const;
    const std::string& getNotice() const;

    bool isWaitingForLobbyReset() const;
    void requestReturnToLobby();

private:
    using Clock = std::chrono::steady_clock;

    enum class SessionPhase
    {
        Disconnected,
        Connecting,
        Joining,
        Joined,
        Failed
    };

    void enter(SessionPhase next);
    bool advanceConnection();
    void fail(std::string message);

    Client actualClient;
    ClientProxy client;
    Game game;
    RoundController round;

    SessionPhase sessionPhase = SessionPhase::Disconnected;
    Clock::time_point stateEnteredAt{};
    std::string localName;
    std::string errorMessage;

    static constexpr std::chrono::seconds ConnectTimeout{10};
    static constexpr std::chrono::seconds JoinTimeout{10};
};