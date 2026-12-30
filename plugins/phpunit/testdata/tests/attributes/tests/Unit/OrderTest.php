<?php

namespace Tests\Unit;

use PHPUnit\Framework\TestCase;

final class OrderTest extends TestCase
{
    /** @test */
    public function ignoredWithoutAnnotations(): void
    {
    }

    public function testOrder(): void
    {
        $this->assertTrue(true);
    }
}

final class NotRunTest extends TestCase
{
    public function testNever(): void
    {
    }
}
