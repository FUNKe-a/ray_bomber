#include "Lobby.hpp"

#include <utility>

Lobby::Lobby(std::string localName)
    : localName(std::move(localName))
{
}

void Lobby::apply(const LobbyJoined& event)
{
    localPlayerId = event.id;
    leaderId = event.leader_id;
    joinedLobby = true;

    auto& participant = ensureMember(event.id);

    if (participant.getName().empty())
        participant.setName(localName);

    participant.setColor(event.color);

	for (const auto& player : event.players) {
		auto& other = ensureMember(player.id);
		other.setName(player.username);
		other.setColor(player.color);
        other.setReady(player.is_ready);
	}
}

void Lobby::apply(const LobbyLeaderChanged& event)
{
    leaderId = event.id;
}

void Lobby::apply(const PlayerJoined& event)
{
    auto& participant = ensureMember(event.id);
    participant.setName(event.name);
    participant.setColor(event.color);
}

void Lobby::apply(const PlayerLeft& event)
{
    members.erase(event.id);

    if (joinedLobby && event.id == localPlayerId)
        joinedLobby = false;

    if (leaderId && event.id == *leaderId)
    {
        leaderId.reset();
    }
}

void Lobby::apply(const PlayerReadyChanged& event)
{
    ensureMember(event.id).setReady(event.ready);
}


LobbyMember& Lobby::ensureMember(std::uint32_t id)
{
    return members.try_emplace(id, id).first->second;
}

const LobbyMember* Lobby::getMember(std::uint32_t id) const
{
    const auto it = members.find(id);
    return it == members.end() ? nullptr : &it->second;
}

const LobbyMember* Lobby::getLocalMember() const
{
    return joinedLobby ? getMember(localPlayerId) : nullptr;
}

bool Lobby::isLocalPlayerLeader() const
{
    return joinedLobby && leaderId == localPlayerId;
}

void Lobby::clearReadiness()
{
    for (auto& entry : members)
        entry.second.setReady(false);
}