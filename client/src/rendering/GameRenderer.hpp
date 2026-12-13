#pragma once

#include <raylib.h>

class Game;
class Map;

class GameRenderer
{
public:
    GameRenderer() = default;
    ~GameRenderer();
    GameRenderer(const GameRenderer&) = delete;
    GameRenderer& operator=(const GameRenderer&) = delete;

    bool loadTextures(const char* tilePath, const char* playerPath);
    void render(const Game& game, Rectangle viewport) const;

private:
    static constexpr int SpriteSize = 16;
    static constexpr int TileSize = SpriteSize * 3;

    Texture2D tiles{};
    Texture2D playerSprite{};

    void unloadTextures();
    void drawMap(const Map& map) const;
    void drawPlayers(const Game& game) const;
};
