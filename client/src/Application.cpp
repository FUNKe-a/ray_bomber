#include "Application.hpp"

#include "Scene.hpp"
#include "UI.hpp"

#include <string>
#include <raylib.h>
#include <utility>
#include <stdexcept>

namespace
{
    constexpr int ScreenWidth = 1040;
    constexpr int ScreenHeight = 656;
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
    
    const std::string fontPath = std::string(GetApplicationDirectory()) + "assets/fonts/ui.ttf";
    if (!UI::loadFont(fontPath.c_str()))
    {
        TraceLog(LOG_ERROR, "Could not load UI font: %s", fontPath.c_str());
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

    UI::unloadFont();
    CloseWindow();

    return 0;
}
