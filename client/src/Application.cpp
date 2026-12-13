#include "Application.hpp"

#include "Scene.hpp"
#include "UI.hpp"

#include <string>
#include <raylib.h>
#include <utility>
#include <stdexcept>

namespace
{
    // Leave a 19 x 13 tile arena beside the HUD at 3x pixel scale.
    constexpr int ScreenWidth = 19 * 48 + 272 + 16 * 3;
    constexpr int ScreenHeight = 13 * 48 + 16 * 2;
    constexpr int TargetFramesPerSecond = 60;
}

Application::Application()
    : facade(session),
      factory(session, settings, facade)
{
}

Application::~Application() = default;

void Application::showScene(SceneTransition transition)
{
    auto nextScene = factory.create(
        transition.target,
        std::move(transition.errorMessage)
    );

    scene = std::move(nextScene);
    activeSceneType = transition.target;
}

bool Application::syncSessionScene()
{
    using State = GameSession::State;

    SceneType target;
    switch (session.getState())
    {
        case State::Connecting:
        case State::Joining:
            target = SceneType::Connecting;
            break;

        case State::Joined:
        case State::PreparingMatch:
        case State::WaitingForMatchStart:
            target = SceneType::Lobby;
            break;

        case State::Playing:
            target = SceneType::Playing;
            break;

        case State::Finished:
            target = SceneType::Results;
            break;

        case State::Failed:
        {
            // disconnect() clears the session error, so copy it first.
            std::string message = session.getError();
            if (message.empty())
                message = "Connection lost.";

            session.disconnect();
            showScene({SceneType::Menu, std::move(message)});
            return true;
        }

        case State::Disconnected:
            if (activeSceneType == SceneType::Menu ||
                activeSceneType == SceneType::Settings)
            {
                return false;
            }

            showScene({SceneType::Menu, "Disconnected from server."});
            return true;

        default:
            throw std::logic_error("Unknown session state.");
    }

    if (target == activeSceneType)
        return false;

    showScene({target, {}});
    return true;
}

int Application::run()
{
    SetTraceLogLevel(LOG_DEBUG);
    InitWindow(ScreenWidth, ScreenHeight, "Ray Bomber");
    
    const std::string assets = std::string(GetApplicationDirectory()) + "assets/";
    const std::string fontPath = assets + "fonts/ui.ttf";
    if (!UI::loadFont(fontPath.c_str()))
    {
        TraceLog(LOG_ERROR, "Could not load UI font: %s", fontPath.c_str());
        CloseWindow();
        return 1;
    }
    
    const std::string tilePath = assets + "Tiles.png";
    const std::string playerPath = assets + "Player.png";
    if (!facade.loadTextures(tilePath.c_str(), playerPath.c_str()))
    {
        TraceLog(LOG_ERROR, "Could not load game textures from %s", assets.c_str());
        UI::unloadFont();
        CloseWindow();
        return 1;
    }

    SetTargetFPS(TargetFramesPerSecond);

    showScene({SceneType::Menu, {}});

    SetExitKey(KEY_NULL);

    while (!WindowShouldClose())
    {
        facade.update();

        if (!syncSessionScene())
        {
            if (auto transition = scene->update())
            {
                showScene(std::move(*transition));
            }
            else
            {
                // A user action can change the session during scene->update().
                // Connect is the common case.
                syncSessionScene();
            }
        }

        BeginDrawing();
        ClearBackground(Color{20, 20, 20, 255});

        scene->render();

        EndDrawing();
    }

    scene.reset();
    session.disconnect();

    facade.unloadTextures();
    UI::unloadFont();
    CloseWindow();

    return 0;
}
