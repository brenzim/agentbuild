package com.example;

public class WarningUser {
    public void useDeprecated() {
        DeprecatedClass dc = new DeprecatedClass();
        dc.oldMethod(); // This generates a deprecation warning
    }
}
