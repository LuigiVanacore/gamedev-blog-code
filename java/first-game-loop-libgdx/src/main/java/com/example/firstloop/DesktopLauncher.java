package com.example.firstloop;

import com.badlogic.gdx.backends.lwjgl3.Lwjgl3Application;
import com.badlogic.gdx.backends.lwjgl3.Lwjgl3ApplicationConfiguration;

public class DesktopLauncher {
    public static void main(String[] args) {
        Lwjgl3ApplicationConfiguration config = new Lwjgl3ApplicationConfiguration();
        config.setTitle("First game loop");
        config.setWindowedMode(960, 720);
        config.useVsync(true);
        config.setForegroundFPS(0); // let vsync drive the rate

        new Lwjgl3Application(new FirstLoopGame(), config);
    }
}
