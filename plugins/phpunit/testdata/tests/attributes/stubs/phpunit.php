<?php

namespace PHPUnit\Framework;

abstract class Assert
{
}

abstract class TestCase extends Assert
{
    public static function setUpBeforeClass(): void
    {
    }

    protected function setUp(): void
    {
    }
}
