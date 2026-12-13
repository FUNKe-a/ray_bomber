#pragma once

#include "EventSignal.hpp"
#include "GameEvent.hpp"
#include "GameNotification.hpp"
#include "Map.hpp"

#include <cstdint>
#include <optional>
#include <unordered_map>
#include <utility>

class Lobby;

struct RoundPlayer
{
    int x;
    int y;
    PlayerStats stats;
    bool eliminated = false;
};

class RoundWorld
{
public:
    using Players = std::unordered_map<std::uint32_t, RoundPlayer>;
    using PresentationCallback = EventSignal<GameNotification>::Callback;
    using PresentationSubscription = EventSignal<GameNotification>::Subscription;

    bool prepareRound(const MatchSetupReceived& setup, const Lobby& lobby);
    void clear();
    void removePlayer(std::uint32_t id);

    void apply(const MatchStarted& event);
    void apply(const PlayerMoved& event);
    void apply(const WorldSnapshotReceived& event);
    void apply(const PlayerEliminatedReceived& event);
    void apply(const ActionRejectedReceived& event);

    const Players& getPlayers() const { return players; }
    const RoundPlayer* getPlayer(std::uint32_t id) const;

    const Map& getMap() const { return map; }
    const RoundRules& getRoundRules() const { return roundRules; }
    std::uint64_t getRoundId() const { return roundId; }
    std::uint64_t getServerTick() const { return serverTick; }
    std::optional<std::uint64_t> getLastBoardTick() const { return lastBoardTick; }

    const std::optional<ActionRejectedReceived>& getLastActionRejection() const
    {
        return lastActionRejection;
    }

    PresentationSubscription observe(PresentationCallback callback)
    {
        return presentationEvents.subscribe(std::move(callback));
    }

private:
    Map map;
    Players players;
    RoundRules roundRules;
    std::uint64_t roundId = 0;
    std::uint64_t serverTick = 0;
    std::uint64_t roundStartTick = 0;
    std::optional<std::uint64_t> lastBoardTick;
    std::unordered_map<std::uint32_t, std::uint64_t> lastMovementTicks;
    std::optional<ActionRejectedReceived> lastActionRejection;
    EventSignal<GameNotification> presentationEvents;
};
