#include "RoundWorld.hpp"
#include "Lobby.hpp"

#include <algorithm>
#include <unordered_set>

void RoundWorld::apply(const MatchStarted& event)
{
    if (roundId == 0 || event.roundId != roundId)
        return;

    roundStartTick = event.serverTick;
    serverTick = std::max(serverTick, event.serverTick);
}

void RoundWorld::apply(const WorldSnapshotReceived& event)
{
    if (roundId == 0 || event.roundId != roundId)
        return;

    if (event.serverTick < roundStartTick)
        return;

    // Board and player stats share one snapshot per tick.
    if (lastBoardTick && event.serverTick <= *lastBoardTick)
        return;

    // The arena size is fixed for the round.
    if (event.board.width != static_cast<std::uint32_t>(map.getWidth()) ||
        event.board.height != static_cast<std::uint32_t>(map.getHeight()))
        return;

    auto nextMap = Map::fromBoard(event.board);
    if (!nextMap || event.playerStats.size() != players.size())
        return;

    for (const auto& [id, stats] : event.playerStats)
    {
        if (!players.contains(id) || stats.lives > roundRules.startingLives ||
            stats.bombCapacity == 0 ||
            stats.blastRange == 0 || stats.movementIntervalTicks == 0)
            return;
    }

    map.swap(*nextMap);
    for (const auto& [id, stats] : event.playerStats)
        players.at(id).stats = stats;

    lastBoardTick = event.serverTick;
    serverTick = std::max(serverTick, event.serverTick);

    presentationEvents.notify(GameNotification{
        WorldSnapshotApplied{event.roundId, event.serverTick}
    });
}

void RoundWorld::apply(const ActionRejectedReceived& event)
{
    if (roundId == 0 || event.roundId != roundId || event.requestId == 0)
        return;

    lastActionRejection = event;

    presentationEvents.notify(GameNotification{
        GameplayActionRejected{event.roundId, event.requestId, event.reason}
    });
}

void RoundWorld::apply(const PlayerMoved& event)
{
    if (roundId == 0 || event.roundId != roundId || event.serverTick < roundStartTick)
        return;

    const auto playerIt = players.find(event.id);

    if (playerIt == players.end() || playerIt->second.eliminated)
        return;

    if (!map.contains(event.x, event.y))
        return;

    const auto tickIt = lastMovementTicks.find(event.id);

    if (tickIt != lastMovementTicks.end() && event.serverTick < tickIt->second)
        return;

    // Store the tick first because inserting a new entry can allocate.
    lastMovementTicks.insert_or_assign(event.id, event.serverTick);
    playerIt->second.x = event.x;
    playerIt->second.y = event.y;
    serverTick = std::max(serverTick, event.serverTick);
}

void RoundWorld::apply(const PlayerEliminatedReceived& event)
{
    if (roundId == 0 || event.roundId != roundId || event.serverTick < roundStartTick)
        return;

    const auto it = players.find(event.playerId);

    if (it == players.end() || it->second.eliminated)
        return;

    it->second.eliminated = true;
    it->second.stats.lives = 0;

    serverTick = std::max(serverTick, event.serverTick);

    presentationEvents.notify(GameNotification{
        PlayerEliminationApplied{event.roundId, event.serverTick, event.playerId, event.reason}
    });
}

bool RoundWorld::prepareRound(const MatchSetupReceived& setup, const Lobby& lobby)
{
    if (!lobby.hasJoinedLobby() || setup.roundId == 0 ||
        setup.roundId == roundId || !setup.rules.isValid())
    {
        return false;
    }

    auto nextMap = Map::fromBoard(setup.board);
    if (!nextMap || setup.spawns.size() != lobby.getMembers().size())
        return false;

    for (const auto tile : nextMap->getCells())
    {
        if (tile != Tile::Floor && tile != Tile::Wall && tile != Tile::Crate)
            return false;
    }

    Players nextPlayers;
    std::unordered_set<std::size_t> occupiedCells;
    const PlayerStats initialStats{
        setup.rules.startingLives,
        setup.rules.bombCapacity,
        setup.rules.blastRange,
        setup.rules.movementIntervalTicks
    };

    for (const auto& spawn : setup.spawns)
    {
        if (!lobby.getMember(spawn.id) ||
            !nextMap->contains(spawn.x, spawn.y) ||
            nextMap->getTile(spawn.x, spawn.y) != Tile::Floor)
        {
            return false;
        }

        const auto cell =
            static_cast<std::size_t>(spawn.y) *
            static_cast<std::size_t>(nextMap->getWidth()) +
            static_cast<std::size_t>(spawn.x);

        if (!occupiedCells.insert(cell).second)
            return false;

        if (!nextPlayers.emplace(spawn.id, RoundPlayer{spawn.x, spawn.y, initialStats}).second)
            return false;
    }

    if (!nextPlayers.contains(lobby.getLocalPlayerId()))
        return false;

    map.swap(*nextMap);
    players.swap(nextPlayers);
    roundId = setup.roundId;
    roundRules = setup.rules;
    serverTick = 0;
    roundStartTick = 0;
    lastBoardTick.reset();
    lastMovementTicks.clear();
    lastActionRejection.reset();
    return true;
}

const RoundPlayer* RoundWorld::getPlayer(std::uint32_t id) const
{
    const auto it = players.find(id);
    return it == players.end() ? nullptr : &it->second;
}

void RoundWorld::removePlayer(std::uint32_t id)
{
    players.erase(id);
    lastMovementTicks.erase(id);
}

void RoundWorld::clear()
{
    map = Map{};
    players.clear();
    roundRules = {};
    roundId = 0;
    serverTick = 0;
    roundStartTick = 0;
    lastBoardTick.reset();
    lastMovementTicks.clear();
    lastActionRejection.reset();
}
