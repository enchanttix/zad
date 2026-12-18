package org.example.demo;

import javafx.fxml.FXML;
import javafx.scene.control.CheckBox;
import javafx.scene.control.Label;
import javafx.scene.paint.Color;

public class HelloController {
    @FXML
    private Label welcomeText;

    @FXML
    private Label hiText;

    @FXML
    private CheckBox hiCheckBox;

    @FXML
    protected void onHelloButtonClick() {
        welcomeText.setText("Welcome to JavaFX Application!");
    }

    @FXML
    protected void onHiButtonClick() {
        hiText.setText("Hi");
    }

    @FXML
    protected void onRedCheckBox() {
        if (hiCheckBox.isSelected()) {
            hiText.setTextFill(Color.RED);
        } else {
            hiText.setTextFill(Color.BLUE);
        }
    }
}
