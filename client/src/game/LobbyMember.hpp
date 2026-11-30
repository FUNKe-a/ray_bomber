#pragma once

#include "GameTypes.hpp"
#include <cstdint>
#include <string>

class LobbyMember
{
public:
    explicit LobbyMember(std::uint32_t id);

    std::uint32_t getId() const;

    const std::string& getName() const;
    void setName(std::string name);
    
    PlayerColor getColor() const;
    void setColor(PlayerColor color);
    
    bool isReady() const;
    void setReady(bool ready);

private:
    std::uint32_t id;
    std::string name;
    PlayerColor color = PlayerColor::Unknown;
    bool ready = false;
};
