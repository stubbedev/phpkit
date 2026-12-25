<?php
namespace ReplacedTags;
/**
 * @method string greet(string $x)
 * @method int count()
 * @method static int make(int $x)
 * @property int $size
 * @property-read int $read
 */
class Answering
{
    /** @param list<mixed> $arguments */ public function __call(string $name, array $arguments): mixed { return $name; }
    /** @param list<mixed> $arguments */ public static function __callStatic(string $name, array $arguments): mixed { return $name; }
    public function __get(string $name): mixed { return $name; }
    public function __set(string $name, mixed $value): void {}
    public function other(): mixed { return $this->unknown('x'); }
}
final class Strict extends Answering
{
    public string $size = 'a';
    public string $read = 'a';
    public function greet(int $times): string { return str_repeat('a', max(0, $times)); }
    public function count(): string { return 'a'; }
    public static function make(int $x, int $y): int { return $x; }
    public function unknown(int $x): int { return $x; }
}
final class Fine extends Answering
{
    public int $size = 1;
    public int $read = 1;
    public function greet(string $times, int $more = 1): string { return $times; }
    public function count(): int { return 1; }
    public static function make(int|string $x): int { return (int) $x; }
}
function a(Answering $a): int { $a->size = 5; return $a->size + $a->count() + $a->read; }
/** @template T
 * @method T first()
 * @method static static make()
 * @method void add(T $item, T ...$more)
 * @property T $item
 * @property-read T $read
 * @property-write int $write
 */
interface Listed {}
/** @implements Listed<int> */
final class Ints implements Listed { public int $item = 1; public int $read = 1; public int|string $write = 1;
    public function first(): int { return 1; } public static function make(): static { return new static(); } public function add(int ...$items): void {} }
/** @implements Listed<int> */
final class Texts implements Listed { public int|string $item = 1; public ?int $read = 1; public string $write = '';
    public function first(): string { return ''; } public function make(): static { return $this; } public function add(int $items): void {} public function own(): void {} }
trait Firsts { public function first(): string { return ''; } }
/** @implements Listed<int> */
final class Traited implements Listed { use Firsts; public readonly int $item; public function __construct() { $this->item = 1; } }
/** @implements Listed<int> */
class Base implements Listed { public function first(): int { return 1; } }
final class Down extends Base { public function add(int|string $items, int ...$more): void {} }
