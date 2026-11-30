#include "LobbyMember.hpp"
#include <utility>

LobbyMember::LobbyMember(std::uint32_t id) : id(id) {}

std::uint32_t LobbyMember::getId() const 
{ 
    return id; 
}

const std::string& LobbyMember::getName() const 
{ 
    return name; 
}

void LobbyMember::setName(std::string value) 
{ 
    name = std::move(value); 
}

PlayerColor LobbyMember::getColor() const 
{ 
    return color; 
}

void LobbyMember::setColor(PlayerColor value) 
{ 
    color = value; 
}

bool LobbyMember::isReady() const 
{ 
    return ready; 
}

void LobbyMember::setReady(bool value) 
{ 
    ready = value; 
}
