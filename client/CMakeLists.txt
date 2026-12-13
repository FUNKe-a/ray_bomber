cmake_minimum_required(VERSION 4.3)

project(ray_bomber
  VERSION 0.1.0
  LANGUAGES CXX
)

include(cmake/options.cmake)
include(cmake/fetch.cmake)
include(cmake/generate.cmake)

add_subdirectory(src)

option(BUILD_TESTING "Build client tests" OFF)
if(BUILD_TESTING)
  enable_testing()
  add_executable(round_world_test tests/RoundWorldTest.cpp)
  target_link_libraries(round_world_test PRIVATE networking)
  add_test(NAME round_world COMMAND round_world_test)

  add_executable(game_renderer_test tests/GameRendererTest.cpp)
  target_link_libraries(game_renderer_test PRIVATE rendering game_logic)
  add_test(NAME game_renderer COMMAND game_renderer_test
    "${CMAKE_CURRENT_SOURCE_DIR}/assets/Tiles.png"
    "${CMAKE_CURRENT_SOURCE_DIR}/assets/Player.png")
  set_tests_properties(game_renderer PROPERTIES SKIP_RETURN_CODE 77)
endif()
