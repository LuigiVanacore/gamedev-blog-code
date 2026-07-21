package com.example.firstloop;

import com.badlogic.gdx.ApplicationAdapter;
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
        draw();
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

    @Override
    public void dispose() {
        shapes.dispose();
    }
}
