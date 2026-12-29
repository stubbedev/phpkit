<?php
namespace Promises;
final class Leaf { public function __construct(public ?string $name = null) {} }
/** @phpstan-assert string $x */
function nothing(mixed $x): void {}
/** @phpstan-assert string $x */
function wrongBranch(mixed $x): void { if (is_string($x)) { throw new \InvalidArgumentException(); } }
/** @phpstan-assert string $x */
function early(mixed $x, bool $skip): void { if ($skip) { return; } if (!is_string($x)) { throw new \InvalidArgumentException(); } }
/** @phpstan-assert-if-true string $x */
function always(mixed $x): bool { return true; }
/** @phpstan-assert-if-true string $x */
function other(mixed $x): bool { return is_int($x); }
/** @phpstan-assert-if-false string $x */
function reversed(mixed $x): bool { return is_string($x); }
/** @phpstan-assert !null $x */
function denied(mixed $x): void { if ($x === false) { throw new \InvalidArgumentException(); } }
/** @psalm-assert non-empty-string $x */
function weaker(mixed $x): void { if (!is_string($x)) { throw new \InvalidArgumentException(); } }
/** @phpstan-assert string $x */
function replaced(mixed $x): void { $x = 'text'; }
/** @phpstan-assert string $x->name */
function member(Leaf $x): void {}

/** @phpstan-assert string $x */
function shown(mixed $x): void { if (!is_string($x)) { throw new \InvalidArgumentException(); } }
/** @phpstan-assert string $x */
function through(mixed $x): void { shown($x); }
/** @phpstan-assert string $x */
function builtin(mixed $x): void { assert(is_string($x)); }
/** @phpstan-assert-if-true string $x */
function tested(mixed $x): bool { return is_string($x); }
/** @phpstan-assert-if-true non-empty-string $x */
function testedBoth(mixed $x): bool { if (!is_string($x)) { return false; } return $x !== ''; }
/** @phpstan-assert-if-true string $x
 * @phpstan-assert-if-false !string $x */
function delegated(mixed $x): bool { return tested($x) ? true : false; }
/** @phpstan-assert-if-false string $x */
function notText(mixed $x): bool { return !is_string($x); }
/** @phpstan-assert !null $x */
function present(mixed $x): void { if ($x === null) { throw new \InvalidArgumentException(); } }
/** @phpstan-assert string $x->name */
function named(Leaf $x): void { if ($x->name === null) { throw new \InvalidArgumentException(); } }
/** @template T of object
 * @param class-string<T> $class
 * @phpstan-assert T $x */
function instance(mixed $x, string $class): void { if (!$x instanceof $class) { throw new \InvalidArgumentException(); } }
/** @phpstan-assert list<int> $x */
function ints(mixed $x): void {
    if (!is_array($x) || !array_is_list($x)) { throw new \InvalidArgumentException(); }
    foreach ($x as $item) { if (!is_int($item)) { throw new \InvalidArgumentException(); } }
}
/** @phpstan-assert never $x */
function stops(mixed $x): never { throw new \InvalidArgumentException(); }

interface Check {
    /** @phpstan-assert-if-true string $value */
    public function accepts(mixed $value): bool;
}
abstract class Base {
    /** @phpstan-assert string $value */
    abstract public function check(mixed $value): void;
}
final class Text extends Base implements Check {
    public function accepts(mixed $value): bool { return is_string($value); }
    public function check(mixed $value): void { shown($value); }
}
final class Anything extends Base implements Check {
    public function accepts(mixed $given): bool { return $given !== null; }
    public function check(mixed $given): void {}
}
final class Holder {
    private ?Leaf $leaf = null;
    /** @phpstan-assert !null $this->leaf */
    public function open(): void { if ($this->leaf === null) { throw new \LogicException(); } }
    /** @phpstan-assert !null $this->leaf */
    public function fill(): void { $this->leaf = new Leaf(); }
    /** @phpstan-assert-if-true !null $this->leaf */
    public function has(): bool { return $this->leaf !== null; }
    /** @phpstan-assert-if-true !null $this->leaf */
    public function had(): bool { return true; }
    /** @phpstan-assert !null $this->leaf */
    public function close(): void { $this->leaf = null; }
}
/** @template V */
interface Bag {
    /** @return V|null */
    public function first(): mixed;
    /** @phpstan-assert-if-false V $this->first() */
    public function isEmpty(): bool;
}
/** @template T
 * @implements Bag<T> */
final class Items implements Bag {
    /** @param list<T> $items */
    public function __construct(private array $items) {}
    public function first(): mixed { return $this->items[0] ?? null; }
    public function isEmpty(): bool { return $this->items === []; }
    /** @phpstan-assert-if-true T $this->first() */
    public function filled(): bool { return !$this->isEmpty(); }
    /** @phpstan-assert-if-true T $this->first() */
    public function tested(): bool { return $this->first() !== null; }
}
trait Texts {
    /** @phpstan-assert string $x */
    public static function text(mixed $x): void { if (is_int($x)) { throw new \InvalidArgumentException(); } }
}
final class UsesTexts { use Texts; }
/** @phpstan-assert string $x */
function later(mixed $x): \Generator { if (!is_string($x)) { throw new \InvalidArgumentException(); } yield 1; }
class Ended { public function __destruct() { Owner::$last?->close(); } }
final class Owner {
    public static ?self $last = null;
    private ?Ended $ended = null;
    public function __construct() { self::$last = $this; }
    /** @phpstan-assert !null $this->ended */
    public function renew(): void { $this->ended = new Ended(); }
    public function close(): void { $this->ended = null; }
    public function open(): bool { return $this->ended !== null; }
}
$owner = new Owner();
$owner->renew();
$owner->renew();
var_dump($owner->open());
