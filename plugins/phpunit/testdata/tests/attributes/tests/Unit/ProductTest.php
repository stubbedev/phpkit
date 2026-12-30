<?php

namespace Tests\Unit;

use App\Item;
use App\Priced;
use App\Product;
use App\Rounds;
use PHPUnit\Framework\Attributes\AfterClass;
use PHPUnit\Framework\Attributes\CoversClass;
use PHPUnit\Framework\Attributes\CoversClassesThatExtendClass;
use PHPUnit\Framework\Attributes\CoversClassesThatImplementInterface;
use PHPUnit\Framework\Attributes\CoversMethod;
use PHPUnit\Framework\Attributes\CoversNamespace;
use PHPUnit\Framework\Attributes\CoversNothing;
use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\Attributes\DataProviderExternal;
use PHPUnit\Framework\Attributes\Depends;
use PHPUnit\Framework\Attributes\DependsExternal;
use PHPUnit\Framework\Attributes\DependsOnClass;
use PHPUnit\Framework\Attributes\Group;
use PHPUnit\Framework\Attributes\Small;
use PHPUnit\Framework\Attributes\Test;
use PHPUnit\Framework\Attributes\TestDox;
use PHPUnit\Framework\Attributes\TestWith;
use PHPUnit\Framework\Attributes\TestWithJson;
use PHPUnit\Framework\Attributes\Ticket;
use PHPUnit\Framework\Attributes\UsesClass;
use PHPUnit\Framework\Attributes\UsesFunction;
use PHPUnit\Framework\Attributes\UsesTrait;

class Prices
{
    public static function few(): array
    {
        return ['one' => [1], 'two' => [2]];
    }
}

#[CoversClass(Product::class)]
#[CoversMethod(className: '\App\Product', methodName: 'price')]
#[CoversClassesThatExtendClass(Item::class)]
#[CoversClassesThatImplementInterface(Priced::class)]
#[CoversNamespace('App')]
#[UsesClass(Item::class)]
#[UsesTrait(Rounds::class)]
#[UsesFunction('App\total')]
#[Small]
#[Group('unit')]
final class ProductTest extends BaseTestCase
{
    public const PROVIDER = 'prices';

    public static function prices(): iterable
    {
        yield 'a # in the name' => [1];
        yield [2];
    }

    #[AfterClass]
    public static function tidy(): void
    {
    }

    #[DataProvider('prices')]
    #[DataProviderExternal(Prices::class, 'few')]
    public function testPrice(int $price): void
    {
        $this->assertIsInt($price);
    }

    #[Test]
    #[TestDox('Rounds a price')]
    #[Group(Product::GROUP)]
    #[Group('unit')]
    #[Ticket('12')]
    public function rounds(): string
    {
        $this->assertTrue(true);
        return 'x';
    }

    #[TestWith([1])]
    #[TestWith([2], 'second')]
    #[TestWithJson('[3]')]
    public function testWith(int $number): void
    {
        $this->assertIsInt($number);
    }

    #[Depends('rounds')]
    public function testAfter(string $given): void
    {
        $this->assertSame('x', $given);
    }

    #[DependsExternal(OrderTest::class, 'testOrder')]
    #[DependsOnClass(OrderTest::class)]
    #[CoversNothing]
    public function testLater(): void
    {
        $this->assertTrue(true);
    }

    #[DataProvider(self::PROVIDER)]
    public function testNamedByConstant(int $price): void
    {
        $this->assertIsInt($price);
    }

    public function testOverridden(): void
    {
        $this->assertTrue(true);
    }

    protected function testNotPublic(): void
    {
    }

    public function helper(): void
    {
    }
}
