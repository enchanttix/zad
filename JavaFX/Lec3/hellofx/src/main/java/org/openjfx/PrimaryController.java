package org.openjfx;

import java.io.IOException;
//import java.lang.classfile.Label;
import javafx.scene.control.Label;
import javafx.fxml.FXML;

public class PrimaryController {

    @FXML
    private Label txtNew;

    @FXML
    private void switchToSecondary() throws IOException {
        App.setRoot("secondary");
    }

    @FXML
    private void ss() /*throws IOException*/ {
        System.out.println("Hello");
        txtNew.setText("Hello");
        
    }
}
