<?php

namespace App;

use PHPUnit\Framework\TestCase;

final class MockTest extends TestCase
{
    public function testMocks(): void
    {
        $prices = $this->createMock(Prices::class);
        $prices->expects($this->once())->method('total');
        $this->createPartialMock(Prices::class, ['rate']);
        $this->getMockBuilder(Prices::class)->onlyMethods(['tax'])->getMock();
    }
}
