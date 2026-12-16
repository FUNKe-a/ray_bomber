#include "ClientProxy.hpp"

#include <iostream>

ClientProxy::ClientProxy(Client& client)
    : client(client)
{
}

void ClientProxy::connect(const std::string& address, std::uint16_t port)
{
    std::clog << "[ClientProxy] Connecting to "
              << address << ":" << port << '\n';

    client.connect(address, port);
}

void ClientProxy::poll()
{
    client.poll();
}

void ClientProxy::startReceiving()
{
    client.startReceiving();
}

void ClientProxy::disconnect()
{
    std::clog << "[ClientProxy] Disconnecting.\n";
    client.disconnect();
}

IClient::ConnectionState ClientProxy::getConnectionState() const
{
    return client.getConnectionState();
}

bool ClientProxy::isConnected() const
{
    return client.isConnected();
}

const std::string& ClientProxy::getError() const
{
    return client.getError();
}

void ClientProxy::joinLobby(const std::string& name)
{
    std::clog << "[ClientProxy] Joining lobby as " << name << '\n';
    client.joinLobby(name);
}

void ClientProxy::setReady(bool ready)
{
    std::clog << "[ClientProxy] Setting ready: "
              << (ready ? "true" : "false") << '\n';

    client.setReady(ready);
}

void ClientProxy::move(
    Direction direction,
    std::uint64_t roundId,
    std::uint64_t requestId)
{
    std::clog << "[ClientProxy] Sending move request. Round: "
              << roundId << ", request: " << requestId << '\n';

    client.move(direction, roundId, requestId);
}

void ClientProxy::placeBomb(
    std::uint64_t roundId,
    std::uint64_t requestId)
{
    std::clog << "[ClientProxy] Sending bomb request. Round: "
              << roundId << ", request: " << requestId << '\n';

    client.placeBomb(roundId, requestId);
}

void ClientProxy::requestGameStart()
{
    std::clog << "[ClientProxy] Requesting game start.\n";
    client.requestGameStart();
}

void ClientProxy::matchReady(std::uint64_t roundId)
{
    std::clog << "[ClientProxy] Sending match ready. Round: "
              << roundId << '\n';

    client.matchReady(roundId);
}

void ClientProxy::returnToLobby(
    std::uint64_t roundId,
    std::uint64_t requestId)
{
    std::clog << "[ClientProxy] Requesting return to lobby. Round: "
              << roundId << ", request: " << requestId << '\n';

    client.returnToLobby(roundId, requestId);
}

bool ClientProxy::receive(GameEvent& event)
{
    return client.receive(event);
}