#pragma once

#include "IClient.hpp"
#include "Client.hpp"

class ClientProxy : public IClient
{
public:
    explicit ClientProxy(Client& client);

    void connect(const std::string& address, std::uint16_t port) override;
    void poll() override;
    void startReceiving() override;
    void disconnect() override;

    ConnectionState getConnectionState() const override;
    bool isConnected() const override;
    const std::string& getError() const override;

    void joinLobby(const std::string& name) override;
    void setReady(bool ready) override;
    void move(Direction direction, std::uint64_t roundId, std::uint64_t requestId) override;
    void placeBomb(std::uint64_t roundId, std::uint64_t requestId) override;
    void requestGameStart() override;
    void matchReady(std::uint64_t roundId) override;
    void returnToLobby(std::uint64_t roundId, std::uint64_t requestId) override;

    bool receive(GameEvent& event) override;

private:
    Client& client;
};