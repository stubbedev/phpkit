<?php

namespace Tests\Unit;

use PHPUnit\Framework\TestCase;

abstract class BaseTestCase extends TestCase
{
    /**
     * @test
     * @group inherited
     */
    public function shared(): void
    {
        $this->assertTrue(true);
    }

    /** @before */
    public function arrange(): void
    {
    }
}
