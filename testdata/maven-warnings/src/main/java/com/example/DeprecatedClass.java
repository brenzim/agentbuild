package com.example;

public class DeprecatedClass {
    @Deprecated
    public void oldMethod() {
        System.out.println("deprecated");
    }

    public void newMethod() {
        System.out.println("use this instead");
    }
}
