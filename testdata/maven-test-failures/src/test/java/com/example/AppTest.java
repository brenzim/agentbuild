package com.example;

import org.junit.Test;
import org.junit.Ignore;
import static org.junit.Assert.*;

/**
 * Test class with passing, failing, and skipped tests.
 */
public class AppTest {

    private final App app = new App();

    @Test
    public void testAddition() {
        // This test passes
        assertEquals(5, app.add(2, 3));
    }

    @Test
    public void testSubtraction() {
        // This test passes
        assertEquals(2, app.subtract(5, 3));
    }

    @Test
    public void testMultiplication() {
        // This test passes
        assertEquals(6, app.multiply(2, 3));
    }

    @Test
    public void testDivision() {
        // This test FAILS - App.divide has a bug
        assertEquals("Division of 10 by 2 should be 5", 5, app.divide(10, 2));
    }

    @Test
    public void testDivisionByTwo() {
        // This test FAILS - expects 4, gets 8*2=16
        assertEquals(4, app.divide(8, 2));
    }

    @Test
    public void testDivisionError() {
        // This test causes an ERROR (exception, not assertion failure)
        // Dividing by zero would throw ArithmeticException, but our buggy
        // divide() does multiplication, so let's force a null pointer
        App nullApp = null;
        nullApp.divide(1, 1); // NullPointerException
    }

    @Test
    @Ignore("Skipping this test for demonstration")
    public void testSkipped() {
        // This test is skipped
        fail("This should not run");
    }
}
