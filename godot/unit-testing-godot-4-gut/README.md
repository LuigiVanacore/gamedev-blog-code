# Unit Testing a Godot 4 Game with GUT

Code for the article [Unit Testing a Godot 4 Game with GUT](https://luigivanacore.com/godot/unit-testing-godot-4-gut/).

A small battle whose rules live outside of the scenes, and the 14 tests that check it.

Needs [GUT](https://github.com/bitwes/Gut/releases/tag/v9.7.1) 9.7.1 in `addons/gut`. Tested with
Godot 4.8 and 4.7.2.

```sh
GODOT=/path/to/godot ./run_tests.sh
```

The script imports the project, runs the tests, and fails also when a test file was skipped.
On Windows run it from Git Bash. To play the battle by hand, open the project and press F5.

- `core`: the rules, with no nodes.
- `ui`: the screen, two bars and a button.
- `tests`: unit tests for the rules, integration tests for the screen.

[`gut.yml`](../../.github/workflows/gut.yml) runs the same script on GitHub Actions.
