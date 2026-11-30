#include "Game.hpp"

bool Game::applyLobbyEvent(const GameEvent& event)
{
    if (const auto* joined = std::get_if<LobbyJoined>(&event))
        lobby.apply(*joined);
    else if (const auto* leader = std::get_if<LobbyLeaderChanged>(&event))
        lobby.apply(*leader);
    else if (const auto* member = std::get_if<PlayerJoined>(&event))
        lobby.apply(*member);
    else if (const auto* left = std::get_if<PlayerLeft>(&event))
    {
        lobby.apply(*left);
        world.removePlayer(left->id);
    }
    else if (const auto* ready = std::get_if<PlayerReadyChanged>(&event))
        lobby.apply(*ready);
    else
        return false;

    return true;
}

void Game::resetRound()
{
    world.clear();
    lobby.clearReadiness();
}