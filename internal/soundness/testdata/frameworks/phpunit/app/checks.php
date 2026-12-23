<?php

namespace App;

use PHPUnit\Framework\Assert;

use function PHPUnit\Framework\assertIsString;
use function PHPUnit\Framework\assertNotNull;

function instances(mixed $value, ?Account $account, Account|int|null $either): void
{
    Assert::assertNotNull($account);
    $present = $account;
    Assert::assertNotInstanceOf(Account::class, $either);
    $other = $either;
    Assert::assertInstanceOf(Account::class, $value);
    $instance = $value;
}

function strings(mixed $value): void
{
    Assert::assertIsString($value);
    $string = $value;
}

function ints(mixed $value): void
{
    Assert::assertIsInt($value);
    $int = $value;
}

function floats(mixed $value): void
{
    Assert::assertIsFloat($value);
    $float = $value;
}

function bools(mixed $value): void
{
    Assert::assertIsBool($value);
    $bool = $value;
}

function arrays(mixed $value): void
{
    Assert::assertIsArray($value);
    $array = $value;
}

function numerics(mixed $value): void
{
    Assert::assertIsNumeric($value);
    $numeric = $value;
}

function scalars(mixed $value): void
{
    Assert::assertIsScalar($value);
    $scalar = $value;
}

function objects(mixed $value): void
{
    Assert::assertIsObject($value);
    $object = $value;
}

function callables(mixed $value): void
{
    Assert::assertIsCallable($value);
    $callable = $value;
}

function iterables(mixed $value): void
{
    Assert::assertIsIterable($value);
    $iterable = $value;
}

function lists(mixed $value): void
{
    Assert::assertIsList($value);
    $list = $value;
}

function truths(?bool $a, ?bool $b): void
{
    Assert::assertTrue($a);
    $true = $a;
    Assert::assertFalse($b);
    $false = $b;
}

function untruths(?bool $a, ?bool $b): void
{
    Assert::assertNotTrue($a);
    $notTrue = $a;
    Assert::assertNotFalse($b);
    $notFalse = $b;
}

function same(int|string $a, int|string $b): void
{
    Assert::assertNotSame('x', $b);
    $notSame = $b;
    Assert::assertSame(7, $a);
    $same = $a;
}

function empties(?string $value): void
{
    Assert::assertEmpty($value);
    $empty = $value;
}

/** @param array<int> $values */
function filled(?string $value, array $values): void
{
    Assert::assertNotEmpty($value);
    $filled = $value;
    Assert::assertNotEmpty($values);
    $items = $values;
}

/** @param array<string, int> $values */
function keyed(array $values): void
{
    Assert::assertArrayHasKey('a', $values);
    $keyed = $values;
}

function functions(mixed $value, ?int $number): void
{
    assertNotNull($number);
    $present = $number;
    assertIsString($value);
    $string = $value;
}

function passing(): void
{
    instances(new Account('a@example.com'), new Account('b@example.com'), 3);
    same(7, 'y');
}
