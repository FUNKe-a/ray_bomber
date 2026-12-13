#include "Game.hpp"
#include "GameRenderer.hpp"

#include <cstdlib>
#include <cstdio>

namespace
{
    bool checkPlayers(Image screen, Image strip, Image sprite)
    {
        const Color colors[] = {RED, GREEN, BLUE, YELLOW};
        for (int i = 0; i < 4; ++i)
        {
            for (int y = 0; y < 48; ++y)
            {
                for (int x = 0; x < 48; ++x)
                {
                    const Color floor = GetImageColor(strip, x / 3, y / 3);
                    const Color pixel = GetImageColor(sprite, x / 3, y / 3);
                    const Color expected = ColorAlphaBlend(floor, pixel, colors[i]);
                    const Color actual = GetImageColor(screen, 16 + (i + 1) * 48 + x, 16 + 48 + y);
                    // CPU and GPU blending can round a channel differently.
                    if (std::abs(expected.r - actual.r) > 1 ||
                        std::abs(expected.g - actual.g) > 1 ||
                        std::abs(expected.b - actual.b) > 1)
                    {
                        std::fprintf(stderr, "Player %d differs at pixel (%d, %d)\n", i + 1, x, y);
                        return false;
                    }
                }
            }
        }
        return true;
    }

    bool checkRendering(const char* tilePath, const char* playerPath)
    {
        Game game;
        game.lobby.apply(LobbyJoined{1, 1, PlayerColor::Red, {
            {2, PlayerColor::Green, "Green", true},
            {3, PlayerColor::Blue, "Blue", true},
            {4, PlayerColor::Yellow, "Yellow", true}
        }});
        MatchSetupReceived setup;
        setup.roundId = 1;
        setup.rules = RoundRules{20, 1, 60, 10, 2, 3, 3};
        setup.board = BoardData{19, 13, std::vector<Tile>(19 * 13, Tile::Floor)};
        setup.spawns = {{1, 1, 1}, {2, 2, 1}, {3, 3, 1}, {4, 4, 1}};
        if (!game.world.prepareRound(setup, game.lobby))
            return false;

        WorldSnapshotReceived snapshot{1, 1, setup.board, {}};
        for (const auto& spawn : setup.spawns)
            snapshot.playerStats[spawn.id] = {3, 1, 2, 3};
        for (int i = 0; i < 12; ++i)
            snapshot.board.cells[i] = static_cast<Tile>(i);
        game.world.apply(snapshot);

        GameRenderer renderer;
        if (!renderer.loadTextures(tilePath, playerPath))
            return false;

        BeginDrawing();
        ClearBackground(BLACK);
        renderer.render(game, {16, 16, 19 * 48, 13 * 48});
        Image screen = LoadImageFromScreen();
        EndDrawing();

        Image strip = LoadImage(tilePath);
        Image sprite = LoadImage(playerPath);
        bool matches = IsImageValid(screen) && IsImageValid(strip) &&
                       IsImageValid(sprite) && checkPlayers(screen, strip, sprite);
        for (int y = 0; matches && y < 48; ++y)
        {
            for (int x = 0; x < 12 * 48; ++x)
            {
                const Color expected = GetImageColor(strip, x / 3, y / 3);
                const Color actual = GetImageColor(screen, 16 + x, 16 + y);
                if (!ColorIsEqual(expected, actual))
                {
                    std::fprintf(stderr, "Tile %d differs at pixel (%d, %d)\n", x / 48, x % 48, y);
                    matches = false;
                    break;
                }
            }
        }
        UnloadImage(sprite);
        UnloadImage(strip);
        UnloadImage(screen);
        return matches;
    }
}

int main(int argc, char** argv)
{
    if (argc != 3)
        return 1;
#if defined(__linux__)
    if (!std::getenv("DISPLAY") && !std::getenv("WAYLAND_DISPLAY"))
        return 77;
#endif
    SetConfigFlags(FLAG_WINDOW_HIDDEN);
    InitWindow(1232, 656, "Game rendering test");
    if (!IsWindowReady())
        return 77;
    const bool passed = checkRendering(argv[1], argv[2]);
    CloseWindow();
    return passed ? 0 : 1;
}
