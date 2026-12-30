<?php

namespace App;

use PHPUnit\Framework\Attributes\Before;
use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\Attributes\Test;
use PHPUnit\Framework\TestCase;

final class PriceTest extends TestCase
{
    protected function setUp(): void
    {
    }

    #[Before]
    public function prepare(): void
    {
    }

    #[DataProvider('prices')]
    public function testRounds(float $price): void
    {
    }

    public static function prices(): array
    {
        return [[1.5]];
    }

    #[Test]
    public function rounds(): void
    {
    }

    /**
     * @test
     * @dataProvider old
     */
    public function documented(): void
    {
    }

    public static function old(): array
    {
        return [];
    }

    private function helper(): void
    {
    }
}
