#include "GameFacade.hpp"
#include "GameSession.hpp"

#include "GameRenderer.hpp"

GameFacade::GameFacade(GameSession& session)
    : session(session)
{
}

GameFacade::~GameFacade() = default;

bool GameFacade::loadTextures(const char* tilePath, const char* playerPath)
{
    renderer = std::make_unique<GameRenderer>();
    return renderer->loadTextures(tilePath, playerPath);
}

void GameFacade::unloadTextures()
{
    renderer.reset();
}

void GameFacade::update()
{
    session.update();
}

void GameFacade::handleGameplayInput() const
{
    input.handleInput(session);
}

void GameFacade::renderGame(Rectangle viewport) const
{
    if (renderer)
        renderer->render(session.getGame(), viewport);
}
