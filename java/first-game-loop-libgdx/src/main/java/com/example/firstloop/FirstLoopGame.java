package com.example.firstloop;

import com.badlogic.gdx.ApplicationAdapter;
import com.badlogic.gdx.Gdx;
import com.badlogic.gdx.Input;
import com.badlogic.gdx.graphics.Color;
import com.badlogic.gdx.graphics.OrthographicCamera;
import com.badlogic.gdx.graphics.glutils.ShapeRenderer;
import com.badlogic.gdx.utils.ScreenUtils;
import com.badlogic.gdx.utils.viewport.FitViewport;
import com.badlogic.gdx.utils.viewport.Viewport;

public class FirstLoopGame extends ApplicationAdapter {

    private static final float WORLD_WIDTH = 320f;
    private static final float WORLD_HEIGHT = 240f;
    private static final float PLAYER_SIZE = 16f;
    private static final float PLAYER_SPEED = 120f; // world units per second

    private static final float MAX_DELTA = 1f / 30f; // never simulate more than this

    private ShapeRenderer shapes;
    private Viewport viewport;

    private float x = WORLD_WIDTH / 2f - PLAYER_SIZE / 2f;
    private float y = WORLD_HEIGHT / 2f - PLAYER_SIZE / 2f;

    @Override
    public void create() {
        shapes = new ShapeRenderer();
        viewport = new FitViewport(WORLD_WIDTH, WORLD_HEIGHT, new OrthographicCamera());
    }

    @Override
    public void resize(int width, int height) {
        viewport.update(width, height, true);
    }

    @Override
    public void render() {
        // LibGDX gives you the real elapsed time. Clamp it, or a single long
        // frame teleports the player through the level.
        float dt = Math.min(Gdx.graphics.getDeltaTime(), MAX_DELTA);

        update(dt);
        draw();
    }

    private void update(float dt) {
        float dx = 0f;
        float dy = 0f;

        if (Gdx.input.isKeyPressed(Input.Keys.LEFT) || Gdx.input.isKeyPressed(Input.Keys.A)) dx -= 1f;
        if (Gdx.input.isKeyPressed(Input.Keys.RIGHT) || Gdx.input.isKeyPressed(Input.Keys.D)) dx += 1f;
        if (Gdx.input.isKeyPressed(Input.Keys.DOWN) || Gdx.input.isKeyPressed(Input.Keys.S)) dy -= 1f;
        if (Gdx.input.isKeyPressed(Input.Keys.UP) || Gdx.input.isKeyPressed(Input.Keys.W)) dy += 1f;

        // Normalise so diagonal movement isn't 1.41x faster.
        if (dx != 0f && dy != 0f) {
            final float invSqrt2 = 0.70710678f;
            dx *= invSqrt2;
            dy *= invSqrt2;
        }

        x += dx * PLAYER_SPEED * dt;
        y += dy * PLAYER_SPEED * dt;

        x = clamp(x, 0f, WORLD_WIDTH - PLAYER_SIZE);
        y = clamp(y, 0f, WORLD_HEIGHT - PLAYER_SIZE);
    }

    private void draw() {
        ScreenUtils.clear(0.07f, 0.075f, 0.09f, 1f);

        viewport.apply();
        shapes.setProjectionMatrix(viewport.getCamera().combined);

        shapes.begin(ShapeRenderer.ShapeType.Filled);
        shapes.setColor(new Color(0.604f, 0.549f, 1f, 1f));
        shapes.rect(x, y, PLAYER_SIZE, PLAYER_SIZE);
        shapes.end();
    }

    private static float clamp(float v, float lo, float hi) {
        if (v < lo) return lo;
        if (v > hi) return hi;
        return v;
    }

    @Override
    public void dispose() {
        shapes.dispose();
    }
}
