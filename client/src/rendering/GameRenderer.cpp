#include "GameRenderer.hpp"

#include "Game.hpp"
#include "GameTypes.hpp"
#include "Map.hpp"

#include <algorithm>
#include <cmath>

namespace
{
    Texture2D loadPixelTexture(const char* path, int width, int height)
    {
        const Texture2D texture = LoadTexture(path);
        if (!IsTextureValid(texture))
            return {};

        if (texture.width != width || texture.height != height)
        {
            TraceLog(LOG_ERROR, "Expected %dx%d for %s, got %dx%d",
                     width, height, path, texture.width, texture.height);
            UnloadTexture(texture);
            return {};
        }

        SetTextureFilter(texture, TEXTURE_FILTER_POINT);
        return texture;
    }

    Color toRaylibColor(PlayerColor color, bool isLocalPlayer)
    {
        switch (color)
        {
            case PlayerColor::Red:    return RED;
            case PlayerColor::Green:  return GREEN;
            case PlayerColor::Blue:   return BLUE;
            case PlayerColor::Yellow: return YELLOW;
            case PlayerColor::Unknown:
                break;
        }

        // Preserve the existing fallback for unassigned colors.
        return isLocalPlayer ? BLUE : RED;
    }
}

GameRenderer::~GameRenderer()
{
    unloadTextures();
}

bool GameRenderer::loadTextures(const char* tilePath, const char* playerPath)
{
    constexpr int tileCount = static_cast<int>(Tile::SpeedPenalty) + 1;
    const auto strip = loadPixelTexture(tilePath, tileCount * SpriteSize, SpriteSize);
    if (!IsTextureValid(strip))
        return false;

    const auto sprite = loadPixelTexture(playerPath, SpriteSize, SpriteSize);
    if (!IsTextureValid(sprite))
    {
        UnloadTexture(strip);
        return false;
    }

    unloadTextures();
    tiles = strip;
    playerSprite = sprite;
    return true;
}

void GameRenderer::unloadTextures()
{
    if (tiles.id != 0)
        UnloadTexture(tiles);
    if (playerSprite.id != 0)
        UnloadTexture(playerSprite);
    tiles = {};
    playerSprite = {};
}

void GameRenderer::render(
    const Game& game,
    Rectangle viewport
) const
{
    const auto& map = game.world.getMap();

    if (!IsTextureValid(tiles) || map.getWidth() <= 0 || map.getHeight() <= 0 ||
        viewport.width <= 0 || viewport.height <= 0)
        return;

    const float worldWidth = static_cast<float>(map.getWidth()) * TileSize;
    const float worldHeight = static_cast<float>(map.getHeight()) * TileSize;

    Camera2D camera{};

    // Keep every source pixel an integer number of screen pixels wide.
    const float scale = std::floor(std::min(
        viewport.width / (map.getWidth() * SpriteSize),
        viewport.height / (map.getHeight() * SpriteSize)
    ));
    camera.zoom = std::max(1.0f, scale) * SpriteSize / TileSize;
    camera.offset = {
        std::round(viewport.x + (viewport.width - worldWidth * camera.zoom) / 2),
        std::round(viewport.y + (viewport.height - worldHeight * camera.zoom) / 2)
    };

    BeginScissorMode(
        static_cast<int>(viewport.x),
        static_cast<int>(viewport.y),
        static_cast<int>(viewport.width),
        static_cast<int>(viewport.height)
    );

    BeginMode2D(camera);

    drawMap(map);
    drawPlayers(game);

    EndMode2D();
    EndScissorMode();
}

void GameRenderer::drawMap(const Map& map) const
{
    for (int y = 0; y < map.getHeight(); ++y)
    {
        for (int x = 0; x < map.getWidth(); ++x)
        {
            const int index = static_cast<int>(map.getTile(x, y));
            const Rectangle source{
                static_cast<float>(index * SpriteSize), 0, SpriteSize, SpriteSize
            };
            const Rectangle destination{
                static_cast<float>(x * TileSize), static_cast<float>(y * TileSize),
                TileSize, TileSize
            };
            DrawTexturePro(tiles, source, destination, {}, 0.0f, WHITE);
        }
    }
}

void GameRenderer::drawPlayers(const Game& game) const
{
    for (const auto& [id, player] : game.world.getPlayers())
    {
        if (player.eliminated)
            continue;

        const auto* member = game.lobby.getMember(id);
        if (!member)
            continue;

        const bool isLocal =
            game.lobby.hasJoinedLobby() && id == game.lobby.getLocalPlayerId();

        DrawTextureEx(
            playerSprite,
            {static_cast<float>(player.x * TileSize), static_cast<float>(player.y * TileSize)},
            0.0f,
            static_cast<float>(TileSize) / SpriteSize,
            toRaylibColor(member->getColor(), isLocal)
        );
    }
}
