#include "PlayingScene.hpp"

#include "GameSession.hpp"
#include "GameFacade.hpp"
#include "GameTypes.hpp"
#include "UI.hpp"

#include <raylib.h>

#include <algorithm>
#include <vector>
#include <string>
#include <utility>
#include <string_view>

namespace
{
    constexpr float ScreenMargin = 16.0f;
    constexpr float PanelGap = 16.0f;
    constexpr float HudWidth = 272.0f;

    Rectangle hudRectangle()
    {
        return {
            static_cast<float>(GetScreenWidth()) -
                ScreenMargin - HudWidth,
            ScreenMargin,
            HudWidth,
            static_cast<float>(GetScreenHeight()) -
                2.0f * ScreenMargin
        };
    }

    Rectangle arenaRectangle()
    {
        const auto hud = hudRectangle();

        return {
            ScreenMargin,
            ScreenMargin,
            hud.x - ScreenMargin - PanelGap,
            static_cast<float>(GetScreenHeight()) -
                2.0f * ScreenMargin
        };
    }

    Color playerColor(PlayerColor color)
    {
        switch (color)
        {
            case PlayerColor::Red:    return RED;
            case PlayerColor::Green:  return GREEN;
            case PlayerColor::Blue:   return BLUE;
            case PlayerColor::Yellow: return YELLOW;
            case PlayerColor::Unknown:
                return GRAY;
        }

        return GRAY;
    }
    
    const char* rejectionText(ActionRejectionReason reason)
    {
        switch (reason)
        {
            case ActionRejectionReason::WrongPhase:
                return "Gameplay actions are unavailable.";

            case ActionRejectionReason::StaleRound:
                return "The action belongs to another round.";

            case ActionRejectionReason::PlayerEliminated:
                return "You are eliminated.";

            case ActionRejectionReason::BombCapacityReached:
                return "Bomb capacity reached.";

            case ActionRejectionReason::TileBlocked:
                return "The tile is blocked.";

            case ActionRejectionReason::MoveCooldown:
                return "Movement is on cooldown.";

            case ActionRejectionReason::NotLeader:
                return "Only the leader can perform this action.";

            case ActionRejectionReason::InvalidRequest:
                return "Invalid action.";
        }

        return "Action rejected.";
    }
}

PlayingScene::PlayingScene(GameSession& session, GameFacade& facade)
    : session(session),
      facade(facade),
      presentationSubscription(
          session.observe(
              [this](const GameNotification& notification) {
                  onGameNotification(notification);
              }
          )
      )
{
}

std::optional<SceneTransition> PlayingScene::update()
{
    if (IsKeyPressed(KEY_ESCAPE))
    {
        session.disconnect();
        return SceneTransition{SceneType::Menu, {}};
    }

    facade.handleGameplayInput();
    return std::nullopt;
}

void PlayingScene::render() const
{
    const Rectangle arena = arenaRectangle();

    DrawRectangleRec(arena, Color{225, 225, 225, 255});

    facade.renderGame(arena);
    renderHud(hudRectangle());
}

void PlayingScene::onGameNotification(const GameNotification& notification)
{
    if (const auto* snapshot = std::get_if<WorldSnapshotApplied>(&notification))
    {
        TraceLog(LOG_DEBUG, "WORLD: snapshot applied, tick=%llu",
            static_cast<unsigned long long>(snapshot->serverTick)
        );

        return;
    }

    if (const auto* elimination = std::get_if<PlayerEliminationApplied>(&notification))
    {
        TraceLog( LOG_INFO, "WORLD: player eliminated, id=%u",
            static_cast<unsigned int>(elimination->playerId)
        );

        if (elimination->playerId == session.getGame().lobby.getLocalPlayerId())
        {
            actionMessage = "You are eliminated.";
            actionMessageExpiresAt = GetTime() + 3.0;
        }

        return;
    }

    if (const auto* rejection = std::get_if<GameplayActionRejected>(&notification))
    {
        actionMessage = rejectionText(rejection->reason);
        actionMessageExpiresAt = GetTime() + 2.0;

        TraceLog( LOG_INFO, "ACTION: request=%llu rejected: %s",
            static_cast<unsigned long long>(rejection->requestId),
            actionMessage.c_str()
        );
    }
}

namespace
{
    namespace hud
    {
        constexpr Color panel{29, 29, 29, 255};
        constexpr Color card{42, 42, 42, 255};
        constexpr Color localCard{53, 53, 53, 255};
        constexpr Color text{240, 240, 240, 255};
        constexpr Color muted{165, 165, 165, 255};
        constexpr Color accent{210, 210, 210, 255};
        constexpr Color aliveColor{112, 218, 160, 255};
        constexpr Color eliminatedColor{239, 168, 107, 255};
        constexpr Color line{65, 65, 65, 255};

        void drawMatchHeader(Rectangle bounds, const Game& game, bool spectating)
        {
            const float left = bounds.x;
            const float width = bounds.width;

            // Header
            UI::drawText(
                "MATCH",
                left,
                bounds.y + 16.0f,
                14.0f,
                muted
            );

            UI::drawText(
                "Round ID " + std::to_string(game.world.getRoundId()),
                left,
                bounds.y + 38.0f,
                24.0f,
                text
            );

            const Rectangle statusBox{
                left,
                bounds.y + 76.0f,
                width,
                34.0f
            };

            DrawRectangleRounded(
                statusBox,
                0.2f,
                8,
                spectating
                    ? Color{66, 47, 36, 255}
                    : Color{32, 57, 48, 255}
            );

            UI::drawText(
                spectating ? "SPECTATING" : "IN PLAY",
                statusBox.x + 12.0f,
                statusBox.y + 8.0f,
                17.0f,
                spectating ? eliminatedColor : aliveColor
            );

        }

        float drawPlayerRoster(const Game& game, float left, float y, float width)
        {
            // Roster: local player first, then stable player-ID order.
            std::vector<const LobbyMember*> players;
            players.reserve(game.lobby.getMembers().size());

            int aliveCount = 0;

            for (const auto& [id, member] : game.lobby.getMembers())
            {
                players.push_back(&member);

                const auto* character = game.world.getPlayer(id);
                if (character && !character->eliminated)
                    ++aliveCount;
            }

            const auto localId = game.lobby.getLocalPlayerId();

            std::sort(players.begin(), players.end(),
                [localId](const LobbyMember* first, const LobbyMember* second)
                {
                    const bool firstLocal = first->getId() == localId;
                    const bool secondLocal = second->getId() == localId;

                    if (firstLocal != secondLocal)
                        return firstLocal;

                    return first->getId() < second->getId();
                }
            );

            UI::drawText("PLAYERS", left, y, 14.0f, muted);

            const std::string aliveLabel =
                std::to_string(aliveCount) + " / " +
                std::to_string(players.size()) + " alive";

            UI::drawText(
                aliveLabel,
                left + width - UI::measureText(aliveLabel, 14.0f),
                y,
                14.0f,
                text
            );

            y += 26.0f;

            for (const LobbyMember* player : players)
            {
                const auto* character = game.world.getPlayer(player->getId());
                const bool isLocal = player->getId() == localId;
                const bool eliminated = character && character->eliminated;

                const Rectangle row{left, y, width, 48.0f};

                DrawRectangleRounded(
                    row,
                    0.16f,
                    8,
                    isLocal ? localCard : card
                );

                // Player color matches the arena.
                DrawRectangleRounded(
                    Rectangle{left + 10.0f, y + 14.0f, 20.0f, 20.0f},
                    0.15f,
                    4,
                    Fade(
                        playerColor(player->getColor()),
                        eliminated ? 0.4f : 1.0f
                    )
                );

                std::string name = player->getName();

                if (isLocal)
                    name += " (you)";

                UI::drawFittedText(
                    Rectangle{
                        left + 40.0f,
                        y + 6.0f,
                        width - 50.0f,
                        20.0f
                    },
                    name,
                    17.0f,
                    eliminated ? muted : text
                );

                std::string status = "Not in round";
                if (character)
                    status = eliminated ? "Eliminated" :
                        "Lives " + std::to_string(character->stats.lives) + "/" +
                        std::to_string(game.world.getRoundRules().startingLives);

                if (game.lobby.getLeaderId() &&
                    *game.lobby.getLeaderId() == player->getId())
                {
                    status += "  /  Leader";
                }

                UI::drawText(
                    status,
                    left + 40.0f,
                    y + 29.0f,
                    12.0f,
                    eliminated ? eliminatedColor : aliveColor
                );

                y += 54.0f;
            }

            return y;
        }

        void drawAbilityCards(const PlayerStats& stats, std::uint32_t tickRate,
                              float left, float y, float width)
        {
            UI::drawText("YOUR STATS", left, y, 14.0f, muted);
            y += 24.0f;

            const float gap = 6.0f;
            const float statWidth = (width - 2.0f * gap) / 3.0f;

            const auto drawStat = [&](int column, const char* label, std::string_view value, Color color)
            {
                const Rectangle rectangle{left + column * (statWidth + gap), y, statWidth, 66.0f};
                DrawRectangleRounded(rectangle, 0.15f, 8, card);

                UI::drawCenteredText(
                    Rectangle{rectangle.x, y + 4.0f, statWidth, 34.0f},
                    value, 24, accent
                );

                UI::drawCenteredText(
                    Rectangle{rectangle.x, y + 38.0f, statWidth, 22.0f},
                    label, 13, color
                );
            };

            const double speed = static_cast<double>(tickRate) / stats.movementIntervalTicks;
            drawStat(0, "Bombs", std::to_string(stats.bombCapacity), SKYBLUE);
            drawStat(1, "Range", std::to_string(stats.blastRange), GOLD);
            drawStat(2, "Steps/s", TextFormat("%.1f", speed), LIME);
        }

        void drawControlHints(float left, float controlsY, float width, bool spectating)
        {
            DrawRectangleRec(
                Rectangle{left, controlsY - 10.0f, width, 1.0f},
                line
            );

            const auto drawControl = [&](float rowY,
                                        const char* key,
                                        const char* action,
                                        bool enabled)
            {
                const Rectangle keyBox{left, rowY, 62.0f, 23.0f};

                DrawRectangleRounded(keyBox, 0.15f, 6, card);

                UI::drawCenteredText(
                    keyBox,
                    key,
                    12,
                    enabled ? text : muted
                );

                UI::drawText(
                    action,
                    left + 74.0f,
                    rowY + 3.0f,
                    15.0f,
                    enabled ? text : muted
                );
            };

            drawControl(controlsY, "Arrows", "Move", !spectating);
            drawControl(controlsY + 29.0f, "Space", "Place bomb", !spectating);
            drawControl(controlsY + 58.0f, "Esc", "Disconnect", true);
        }

        void drawStatusMessage(
            Rectangle bounds,
            std::string_view visibleMessage,
            bool spectating
        )
        {
            if (!visibleMessage.empty())
            {
                UI::drawFittedText(bounds, visibleMessage, 13.0f, eliminatedColor);
            }
            else if (spectating)
            {
                UI::drawFittedText(
                    bounds,
                    "You are out. Watching the remaining players.",
                    13.0f,
                    muted
                );
            }
        }
    }
}

void PlayingScene::renderHud(Rectangle bounds) const
{
    const Game& game = session.getGame();
    const RoundPlayer* localPlayer = game.world.getPlayer(game.lobby.getLocalPlayerId());
    const bool spectating = localPlayer && localPlayer->eliminated;

    constexpr float horizontalPadding = 16.0f;
    const Rectangle content{
        bounds.x + horizontalPadding,
        bounds.y,
        bounds.width - 2.0f * horizontalPadding,
        bounds.height
    };

    DrawRectangleRec(bounds, hud::panel);
    hud::drawMatchHeader(content, game, spectating);

    const float rosterBottom = hud::drawPlayerRoster(
        game, content.x, content.y + 130.0f, content.width
    );

    if (localPlayer)
    {
        hud::drawAbilityCards(
            localPlayer->stats, game.world.getRoundRules().tickRateHz,
            content.x, rosterBottom + 10.0f, content.width
        );
    }

    const float bottom = content.y + content.height;

    hud::drawControlHints(
        content.x, bottom - 126.0f, content.width, spectating
    );

    const Rectangle messageBounds{
        content.x, bottom - 30.0f, content.width, 20.0f
    };

    const std::string_view visibleMessage =
        GetTime() < actionMessageExpiresAt
            ? std::string_view{actionMessage}
            : std::string_view{};

    hud::drawStatusMessage(messageBounds, visibleMessage, spectating);
}
