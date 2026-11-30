#pragma once

#include "GameSession.hpp"
#include "GameFacade.hpp"
#include "ConnectionSettings.hpp"
#include "SceneFactory.hpp"
#include "SceneTransition.hpp"

#include <memory>

class Scene;

class Application
{
public:
    Application();
    ~Application();

    Application(const Application&) = delete;
    Application& operator=(const Application&) = delete;

    int run();

private:
    void showScene(SceneTransition transition);
    bool syncSessionScene();

    SceneType activeSceneType = SceneType::Menu;
    ConnectionSettings settings;
    GameSession session;
    GameFacade facade;
    SceneFactory factory;
    std::unique_ptr<Scene> scene;
};
