<?php

namespace Tests;

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\Attributes\DataProviderExternal;
use PHPUnit\Framework\TestCase;

final class ProvidersTest extends TestCase
{
    /**
     * @dataProvider valid
     * @dataProvider Tests\Cases::numbers
     */
    public function testAnnotated(int $n): void
    {
    }

    /**
     * @dataProvider missing
     * @dataProvider Tests\Absent::numbers
     * @dataProvider Tests\Cases::absent
     */
    public function testMissing(int $n): void
    {
    }

    /** @dataProvider hidden */
    public function testHidden(int $n): void
    {
    }

    /** @dataProvider instance */
    public function testInstance(int $n): void
    {
    }

    /** @dataProvider scalar */
    public function testScalar(int $n): void
    {
    }

    #[DataProvider('valid')]
    #[DataProvider('generated')]
    #[DataProviderExternal(Cases::class, 'numbers')]
    public function testAttributes(int $n): void
    {
    }

    #[DataProvider('instance')]
    #[DataProviderExternal(Cases::class, 'absent')]
    public function testBadAttributes(int $n): void
    {
    }

    /** @return array<array{int}> */
    public static function valid(): array
    {
        return [[1]];
    }

    public static function generated(): \Generator
    {
        yield [1];
    }

    /** @return list<array{int}> */
    private static function hidden(): array
    {
        return [[1]];
    }

    /** @return list<array{int}> */
    public function instance(): array
    {
        return [[1]];
    }

    public static function scalar(): int
    {
        return 1;
    }
}
