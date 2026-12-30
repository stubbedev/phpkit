<?php

namespace Tests\Unit;

use PHPUnit\Framework\Attributes\Group;

/**
 * @coversDefaultClass \App\Product
 * @covers ::name
 * @uses \App\Rounds
 * @group unit
 * @small
 */
final class ProductTest extends BaseTestCase
{
    public static function prices(): array
    {
        return ['one' => [1], [2]];
    }

    /**
     * @dataProvider prices
     * @covers \App\Product::price()
     * @covers \App\total
     * @ticket 12
     */
    public function testPrice(int $price): void
    {
        $this->assertIsInt($price);
    }

    /**
     * @test
     * @testdox Rounds a price
     * @depends clone shared
     * @depends \Tests\Unit\OrderTest::class
     * @coversNothing
     */
    public function rounds(): void
    {
        $this->assertTrue(true);
    }

    /**
     * @group ignored beside an attribute
     */
    #[Group('attribute')]
    public function testAttribute(): void
    {
        $this->assertTrue(true);
    }
}
