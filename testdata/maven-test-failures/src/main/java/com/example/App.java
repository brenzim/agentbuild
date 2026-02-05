package com.example;

/**
 * Main application class for testing agentbuild.
 */
public class App {

    public int add(int a, int b) {
        return a + b;
    }

    public int subtract(int a, int b) {
        return a - b;
    }

    public int multiply(int a, int b) {
        return a * b;
    }

    // Intentional bug: division returns wrong result
    public int divide(int a, int b) {
        return a * b; // Bug: should be a / b
    }

    public static void main(String[] args) {
        App app = new App();
        System.out.println("2 + 3 = " + app.add(2, 3));
    }
}
