#pragma once

#include "GameEvent.hpp"
#include "LobbyMember.hpp"

#include <cstdint>
#include <optional>
#include <string>
#include <unordered_map>

class Lobby
{
public:
    explicit Lobby(std::string localName = "Player");

    void apply(const LobbyJoined& event);
    void apply(const LobbyLeaderChanged& event);
    void apply(const PlayerJoined& event);
    void apply(const PlayerLeft& event);
    void apply(const PlayerReadyChanged& event);

    bool hasJoinedLobby() const { return joinedLobby; }
    std::uint32_t getLocalPlayerId() const { return localPlayerId; }
    std::optional<std::uint32_t> getLeaderId() const { return leaderId; }
    bool isLocalPlayerLeader() const;

    using Members = std::unordered_map<std::uint32_t, LobbyMember>;
    const Members& getMembers() const { return members; }
    const LobbyMember* getMember(std::uint32_t id) const;
    const LobbyMember* getLocalMember() const;

    void clearReadiness();

private:
    LobbyMember& ensureMember(std::uint32_t id);

    Members members;
    std::string localName;
    std::uint32_t localPlayerId = 0;
    bool joinedLobby = false;
    std::optional<std::uint32_t> leaderId;
};