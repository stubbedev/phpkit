<?php
namespace PassedOnAssertions;
final class Assert {
    /** @phpstan-assert string $value */
    public static function text(mixed $value, string $message = ''): void { if (!is_string($value)) { throw new \InvalidArgumentException($message); } }
    /** @template T
     * @param T $expected
     * @phpstan-assert T $value */
    public static function same(mixed $expected, mixed $value): void { if ($value !== $expected) { throw new \InvalidArgumentException(); } }
}
/** @phpstan-assert string $x */
function text(mixed $x, string $message = ''): void { Assert::text(...func_get_args()); }
/** @phpstan-assert string $x */
function labelled(mixed $x): void { Assert::text($x, ...func_get_args()); }
/** @template T
 * @param T $expected
 * @phpstan-assert T $value */
function same(mixed $expected, mixed $value): void { Assert::same(...func_get_args()); }

/** @phpstan-assert string $x */
function second(mixed $first, mixed $x): void { Assert::text(...func_get_args()); }
/** @phpstan-assert string $x */
function leftOut(mixed $x = null): void { spare(...func_get_args()); }
/** @phpstan-assert string $x */
function spare(mixed $x = 'spare'): void { if (!is_string($x)) { throw new \InvalidArgumentException(); } }
/** @phpstan-assert string $x */
function within(mixed $x): void { (fn(mixed $y) => Assert::text(...func_get_args()))('other'); }
/** @phpstan-assert string $x */
function enclosed(mixed $x): void { (function (mixed $y): void { Assert::text(...func_get_args()); })('other'); }
/** @phpstan-assert string $x */
function reversed(mixed $x): void { Assert::text(...array_reverse(func_get_args())); }
foreach (['text', 'labelled', 'within', 'enclosed'] as $f) {
    try { (__NAMESPACE__ . "\\$f")(1); echo "$f lets 1 pass\n"; } catch (\InvalidArgumentException $e) { echo "$f refuses 1\n"; }
}
leftOut();
second('a', 1);
echo "leftOut() lets null pass, second() lets 1 pass\n";
