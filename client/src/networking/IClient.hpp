#pragma once

#include "GameEvent.hpp"
#include "GameTypes.hpp"

#include <cstdint>
#include <string>

class IClient
{
public:
    enum class ConnectionState
    {
        Disconnected,
        Connecting,
        Connected,
        Failed
    };

    virtual ~IClient() = default;

    virtual void connect(const std::string& address, std::uint16_t port) = 0;
    virtual void poll() = 0;
    virtual void startReceiving() = 0;
    virtual void disconnect() = 0;

    virtual ConnectionState getConnectionState() const = 0;
    virtual bool isConnected() const = 0;
    virtual const std::string& getError() const = 0;

    virtual void joinLobby(const std::string& name) = 0;
    virtual void setReady(bool ready) = 0;
    virtual void move(Direction direction, std::uint64_t roundId, std::uint64_t requestId) = 0;
    virtual void placeBomb(std::uint64_t roundId, std::uint64_t requestId) = 0;
    virtual void requestGameStart() = 0;
    virtual void matchReady(std::uint64_t roundId) = 0;
    virtual void returnToLobby(std::uint64_t roundId, std::uint64_t requestId) = 0;

    virtual bool receive(GameEvent& event) = 0;
};