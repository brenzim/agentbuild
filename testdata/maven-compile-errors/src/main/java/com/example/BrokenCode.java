package com.example;

public class BrokenCode {
    public void undeclaredVariable() {
        int x = unknownVar;
    }

    public void typeMismatch() {
        String s = 123;
    }

    public void anotherUndeclared() {
        int y = anotherUnknown;
    }
}
