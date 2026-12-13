#include "Lobby.hpp"
#include "ProtobufAdapter.hpp"
#include "RoundWorld.hpp"

#include <stdexcept>

namespace
{
    void check(bool passed, const char* message)
    {
        if (!passed)
            throw std::runtime_error(message);
    }

    template<class Event>
    Event decode(const Envelope& message)
    {
        Envelope received;
        check(received.ParseFromString(message.SerializeAsString()), "Invalid envelope");
        return std::get<Event>(ProtobufAdapter::decode(received).value());
    }
}

int main()
{
    Lobby lobby;
    lobby.apply(LobbyJoined{1, 1, PlayerColor::Red, {{2, PlayerColor::Blue, "Guest", true}}});
    RoundWorld world;
    Envelope setupMessage;
    auto* setup = setupMessage.mutable_match_setup();
    setup->set_round_id(1);
    auto* rules = setup->mutable_rules();
    rules->set_tick_rate_hz(20);
    rules->set_bomb_capacity(1);
    rules->set_bomb_fuse_ticks(60);
    rules->set_blast_duration_ticks(10);
    rules->set_blast_range(2);
    rules->set_movement_interval_ticks(3);
    rules->set_starting_lives(3);
    auto* board = setup->mutable_board();
    board->set_width(9);
    board->set_height(1);
    for (int i = 0; i < 9; ++i)
        board->add_cells(match::TERRAIN_FLOOR);
    for (int id : {1, 2})
    {
        auto* spawn = setup->add_spawns();
        spawn->set_player_id(id);
        spawn->mutable_pos()->set_x(id == 1 ? 0 : 8);
    }
    check(world.prepareRound(decode<MatchSetupReceived>(setupMessage), lobby), "Setup rejected");
    check(world.getPlayer(1)->stats.lives == 3, "Missing initial lives");

    Envelope message;
    auto* snapshot = message.mutable_world_snapshot();
    snapshot->set_round_id(1);
    snapshot->set_server_tick(12);
    auto* arena = snapshot->mutable_board();
    *arena = *board;
    arena->set_cells(1, match::TERRAIN_BONUS_BOMB);
    arena->set_cells(2, match::TERRAIN_BONUS_RANGE);
    arena->set_cells(3, match::TERRAIN_BONUS_SPEED);
    arena->set_cells(4, match::TERRAIN_BONUS_LIFE);
    arena->set_cells(5, match::TERRAIN_PENALTY_BOMB);
    arena->set_cells(6, match::TERRAIN_PENALTY_RANGE);
    arena->set_cells(7, match::TERRAIN_PENALTY_SPEED);
    auto& players = *snapshot->mutable_player_stats();
    for (int id : {1, 2})
    {
        auto& stats = players[id];
        stats.set_lives(id == 1 ? 2 : 3);
        stats.set_bomb_capacity(2);
        stats.set_blast_range(3);
        stats.set_movement_interval_ticks(2);
    }
    world.apply(decode<WorldSnapshotReceived>(message));
    const auto& map = world.getMap();
    check(map.getTile(1, 0) == Tile::BombBonus && map.getTile(2, 0) == Tile::RangeBonus &&
          map.getTile(3, 0) == Tile::SpeedBonus && map.getTile(4, 0) == Tile::LifeBonus &&
          map.getTile(5, 0) == Tile::BombPenalty && map.getTile(6, 0) == Tile::RangePenalty &&
          map.getTile(7, 0) == Tile::SpeedPenalty,
          "Bonus tiles decoded incorrectly");
    const auto& local = world.getPlayer(1)->stats;
    check(local.lives == 2 && local.bombCapacity == 2 && local.blastRange == 3 &&
          local.movementIntervalTicks == 2 && world.getPlayer(2)->stats.lives == 3,
          "Player stats did not match the snapshot");

    snapshot->set_server_tick(11);
    players[1].set_lives(1);
    arena->set_cells(4, match::TERRAIN_FLOOR);
    world.apply(decode<WorldSnapshotReceived>(message));
    check(local.lives == 2 && map.getTile(4, 0) == Tile::LifeBonus, "Stale snapshot applied");
    snapshot->set_server_tick(13);
    players[2].set_lives(4);
    world.apply(decode<WorldSnapshotReceived>(message));
    check(local.lives == 2 && map.getTile(4, 0) == Tile::LifeBonus, "Excess lives accepted");
    players[2].set_lives(3);
    world.apply(decode<WorldSnapshotReceived>(message));
    check(local.lives == 1 && map.getTile(4, 0) == Tile::Floor, "Updated snapshot ignored");

    world.clear();
    setup->set_round_id(2);
    check(world.prepareRound(decode<MatchSetupReceived>(setupMessage), lobby), "New setup rejected");
    check(world.getPlayer(1)->stats.lives == 3 && world.getPlayer(1)->stats.bombCapacity == 1,
          "Previous round stats carried over");
}
