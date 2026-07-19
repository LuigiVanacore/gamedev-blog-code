package com.example.firstloop;

import com.badlogic.gdx.ApplicationAdapter;
import com.badlogic.gdx.utils.ScreenUtils;

public class FirstLoopGame extends ApplicationAdapter {

    @Override
    public void render() {
        draw();
    }

    private void draw() {
        ScreenUtils.clear(0.07f, 0.075f, 0.09f, 1f);
    }
}
