add_library(game_logic)
target_sources(game_logic
  PRIVATE
    Game.cpp
    Lobby.cpp
    LobbyMember.cpp
    Map.cpp
    RoundWorld.cpp

  PUBLIC
    FILE_SET HEADERS
	FILES
	  Game.hpp
	  Map.hpp
	  LobbyMember.hpp
    GameTypes.hpp
    GameEvent.hpp
    EventSignal.hpp
    GameNotification.hpp
    Lobby.hpp
    RoundWorld.hpp
)