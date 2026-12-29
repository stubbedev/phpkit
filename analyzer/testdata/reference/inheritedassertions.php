<?php
namespace InheritedAssertions;
/** @template V */
interface Bag {
    /** @return V|null */
    public function first(): mixed;
    /**
     * @phpstan-assert-if-true null $this->first()
     * @phpstan-assert-if-false V $this->first()
     */
    public function isEmpty(): bool;
}
/**
 * @template T
 * @implements Bag<T>
 */
final class Items implements Bag {
    /** @param list<T> $items */
    public function __construct(private array $items) {}
    public function first(): mixed { return $this->items[0] ?? null; }
    /** Tells whether there is nothing. */
    public function isEmpty(): bool { return $this->items === []; }
}
abstract class Check {
    /** @phpstan-assert-if-true string $value */
    abstract public function accepts(int $line, mixed $value): bool;
    /** @phpstan-assert string $value */
    public static function text(mixed $value): void { if (!is_string($value)) { throw new \InvalidArgumentException(); } }
}
class Text extends Check {
    public function accepts(int $at, mixed $given): bool { return is_string($given); }
    public static function text(mixed $given): void { parent::text($given); }
}
final class Number extends Text {
    /** @phpstan-assert-if-true numeric-string $given */
    public function accepts(int $at, mixed $given): bool { return is_numeric($given) && is_string($given); }
}
/** @param Items<string> $items */
function first(Items $items): string { return $items->isEmpty() ? '' : $items->first(); }
/** @param Items<string> $items */
function nothing(Items $items): string { return $items->isEmpty() ? $items->first() : ''; }
function accepted(Text $check, mixed $value): string { return $check->accepts(1, $value) ? $value : ''; }
function named(Text $check, mixed $value): string { return $check->accepts(given: $value, at: 1) ? $value : ''; }
function refused(Text $check, mixed $value): string { return $check->accepts(1, $value) ? '' : $value; }
function text(mixed $value): string { Text::text($value); return $value; }
/** @return numeric-string */
function number(Number $check, mixed $value): string { return $check->accepts(1, $value) ? $value : '0'; }
