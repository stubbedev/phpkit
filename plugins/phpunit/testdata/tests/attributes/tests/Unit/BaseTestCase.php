<?php

namespace Tests\Unit;

use PHPUnit\Framework\Attributes\Before;
use PHPUnit\Framework\Attributes\Group;
use PHPUnit\Framework\TestCase;

#[Group('base')]
abstract class BaseTestCase extends TestCase
{
    use ChecksLabels;

    protected function setUp(): void
    {
        parent::setUp();
    }

    #[Before]
    public function arrange(): void
    {
    }

    #[Group('inherited')]
    public function testInherited(): void
    {
        $this->assertTrue(true);
    }

    public function testOverridden(): void
    {
        $this->assertTrue(true);
    }
}
