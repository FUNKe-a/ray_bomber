#pragma once

#include "GameSession.hpp"

class GameSession::SessionState
{
public:
    virtual ~SessionState() = default;
    virtual State id() const = 0;

    virtual void checkTimeout(GameSession&) const {}

    virtual void setReady(GameSession&, bool) const {}
    virtual void requestGameStart(GameSession&) const {}
    virtual void move(GameSession&, Direction) const {}
    virtual void placeBomb(GameSession&) const {}
    virtual void requestReturnToLobby(GameSession&) const {}
};

class GameSession::DisconnectedState final : public SessionState
{
public:
    State id() const override { return State::Disconnected; }
};

class GameSession::FailedState final : public SessionState
{
public:
    State id() const override { return State::Failed; }
};

class GameSession::ConnectingState final : public SessionState
{
public:
    State id() const override { return State::Connecting; }
};

class GameSession::JoiningState final : public SessionState
{
public:
    State id() const override { return State::Joining; }
};

class GameSession::JoinedState final : public SessionState
{
public:
    State id() const override { return State::Joined; }

    void setReady(GameSession& session, bool ready) const override
    {
        session.client.setReady(ready);
    }

    void requestGameStart(GameSession& session) const override
    {
        if (session.game.isLocalPlayerLeader())
            session.client.requestGameStart();
    }
};

class GameSession::PreparingMatchState final : public SessionState
{
public:
    State id() const override { return State::PreparingMatch; }

    void checkTimeout(GameSession& session) const override
    {
        if (Clock::now() - session.stateEnteredAt >= PreparationTimeout)
            session.fail("Timed out waiting for the server's match setup.");
    }
};

class GameSession::WaitingForMatchStartState final : public SessionState
{
public:
    State id() const override { return State::WaitingForMatchStart; }

    void checkTimeout(GameSession& session) const override
    {
        if (Clock::now() - session.stateEnteredAt >= MatchStartTimeout)
            session.fail("Timed out waiting for the server to start the match.");
    }
};

class GameSession::PlayingState final : public SessionState
{
public:
    State id() const override { return State::Playing; }

    void move(GameSession& session, Direction direction) const override
    {
        session.sendMove(direction);
    }

    void placeBomb(GameSession& session) const override
    {
        session.sendPlaceBomb();
    }
};

class GameSession::FinishedState final : public SessionState
{
public:
    State id() const override { return State::Finished; }

    void requestReturnToLobby(GameSession& session) const override
    {
        session.sendReturnToLobby();
    }

    void checkTimeout(GameSession& session) const override
    {
        if (session.pendingReturnRequest &&
            Clock::now() - session.returnRequestedAt >= LobbyResetTimeout)
        {
            session.fail("Timed out waiting for the server to return to the lobby.");
        }
    }
};

template<class NextState>
void GameSession::enter()
{
    static const NextState next;
    currentState = &next;
    stateEnteredAt = Clock::now();
}

