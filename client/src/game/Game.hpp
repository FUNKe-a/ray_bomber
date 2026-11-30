#pragma once

#include "Lobby.hpp"
#include "RoundWorld.hpp"

#include <string>
#include <utility>

class Game
{
public:
    explicit Game(std::string localName = "Player")
        : lobby(std::move(localName))
    {
    }

    // Classifies and applies the event once
    bool applyLobbyEvent(const GameEvent& event);
    void resetRound();

    using PresentationCallback = RoundWorld::PresentationCallback;
    using PresentationSubscription = RoundWorld::PresentationSubscription;

    PresentationSubscription observe(PresentationCallback callback)
    {
        return world.observe(std::move(callback));
    }

    Lobby lobby;
    RoundWorld world;
};