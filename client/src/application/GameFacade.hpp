#pragma once

#include "GameplayInput.hpp"

#include <memory>

class GameSession;
class GameRenderer;
struct Rectangle;

class GameFacade
{
public:
    explicit GameFacade(GameSession& session);
    ~GameFacade();

    bool loadTextures(const char* tilePath, const char* playerPath);
    void unloadTextures();

    void update();
    void handleGameplayInput() const;
    void renderGame(Rectangle viewport) const;

private:
    GameSession& session;
    GameplayInput input;
    std::unique_ptr<GameRenderer> renderer;
};
