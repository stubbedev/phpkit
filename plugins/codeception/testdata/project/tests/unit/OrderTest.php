<?php

namespace Tests\unit;

use Codeception\Attribute\Group;
use Codeception\Test\Unit;
use PHPUnit\Framework\Attributes\CoversClass;
use PHPUnit\Framework\Attributes\DataProvider;
use Shop\Order;

#[CoversClass(Order::class)]
class OrderTest extends Unit
{
    protected function setUp(): void {}

    #[Group('totals', 'fast')]
    #[DataProvider('totals')]
    public function testTotal(int $total): void {}

    public static function totals(): array
    {
        return [[1], [2]];
    }
}

class OtherTest extends Unit
{
    public function testOther(): void {}
}
