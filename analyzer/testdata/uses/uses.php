<?php

namespace Uses;

class Magic implements \ArrayAccess, \IteratorAggregate, \Countable, \Stringable
{
    public const LIMIT = 3;

    public static int $made = 0;

    public string $hooked {
        get => strtoupper($this->raw);
        set(string $value) { $this->raw = $value; }
    }

    private string $raw = '';

    /** @var array<string, int> */
    private array $data = [];

    public function __construct() { self::$made++; }

    public function __destruct() { echo 'bye'; }

    public function __get(string $name): int { return $this->data[$name] ?? 0; }

    public function __set(string $name, int $value): void { $this->data[$name] = $value; }

    public function __isset(string $name): bool { return isset($this->data[$name]); }

    public function __unset(string $name): void { unset($this->data[$name]); }

    /** @param array<int, mixed> $args */
    public function __call(string $name, array $args): string { return $name; }

    public function __invoke(int $x): int { return $x * 2; }

    public function __toString(): string { return 'magic'; }

    public function __clone() { $this->raw = ''; }

    public function offsetExists(mixed $offset): bool { return true; }

    public function offsetGet(mixed $offset): int { return 1; }

    public function offsetSet(mixed $offset, mixed $value): void {}

    public function offsetUnset(mixed $offset): void {}

    /** @return \ArrayIterator<int, int> */
    public function getIterator(): \ArrayIterator { return new \ArrayIterator([1]); }

    public function count(): int { return 3; }

    public function real(int $a): int { return $a; }
}

enum Suit
{
    case Hearts;
}

final class Pair
{
    public int $left = 0;

    public ?Pair $next = null;
}

function double(int $x): int { return $x * 2; }

function half(int $x): int { return intdiv($x, 2); }

function properties(Magic $m, Pair $p): void
{
    $m->undeclared;
    $m->undeclared = 3;
    isset($m->undeclared);
    unset($m->undeclared);
    $m->hooked = $m->hooked . 'x';
    $p->left += 2;
    $p->left++;
    [$p->left, $rest] = [1, 2];
    $p->next?->next;
    empty($p->next->left);
    Magic::$made = Magic::$made + Magic::LIMIT;
    Suit::Hearts;
}

function offsets(Magic $m): void
{
    $m['k'];
    $m['k'] = 4;
    isset($m['k']);
    unset($m['k']);
    empty($m['k']);
    $m['k'] ?? 0;
    $m['k'] += 1;
}

final class Items
{
    /** @var array<string, int> */
    public array $items = [];

    /** @var array<string, int> */
    public static array $all = [];

    public ?Items $inner = null;
}

function items(Items $i, Magic $m): void
{
    $i->items['a'] = 1;
    unset($i->items['a']);
    isset($i->items['a']);
    sort($i->items);
    foreach ([1] as $i->items['b']) {
    }
    $i->inner?->items['c'];
    $i->inner->items['d']++;
    Items::$all['e'] = 1;
    $held = &$i->items;
    $m->undeclared ?? 0;
    empty($m->undeclared);
    ['x' => $i->items['f'], 'y' => $i->inner] = ['x' => 1, 'y' => null];
}

function conversions(Magic $m, int $n): void
{
    "text $m";
    'text ' . $m;
    echo $m;
    strlen($m);
    count($m);
    clone $m;
    $m == 'magic';
    foreach ($m as $key => $value) {
    }
    "text $n";
    $m = null;
}

function calls(Magic $m, bool $b, string $unknown, callable $given): void
{
    $m->real(1);
    $m->undefined();
    $m(4);
    $name = $b ? 'double' : 'half';
    $name = __NAMESPACE__ . '\\' . $name;
    $name(1);
    [$m, 'real'](1);
    call_user_func([$m, 'real'], 2);
    array_map('Uses\double', [1, 2]);
    array_map(half(...), [1, 2]);
    $method = $b ? 'real' : 'count';
    $m->$method(1);
    $m->$unknown();
    $unknown();
    $given();
    new $unknown();
    new Magic();
    new Pair();
    nowhere();
}

/** @param Magic|Pair $either */
function unions(object $either, mixed $any, object $some): void
{
    $either->left;
    $any->left;
    $some->run();
    "text $any";
    $any();
}

function loops(Magic $m): void
{
    $current = null;
    while (half(3) > 1) {
        $current?->real(1);
        $current = $m;
    }
    return;
    $m->real(2);
}

trait Counts
{
    private int $seen = 0;

    public function see(): void
    {
        $this->seen++;
        static::saw($this);
    }
}

final class Shop
{
    use Counts;

    public static function saw(self $shop): void {}
}

final class Till
{
    use Counts;

    public static function saw(self $till): void {}
}

final class Plain
{
    public int $n = 0;
}

final class Told implements \JsonSerializable
{
    public function jsonSerialize(): mixed { return 1; }

    public function __serialize(): array { return []; }
}

function holdsPlain(int $n): int
{
    $plain = new Plain();
    $numbers = [$n];

    return $plain->n + count($numbers);
}

function holdsMagic(): void
{
    $magic = [new Magic()];
}

function makesMagic(): Magic { return new Magic(); }

function dropsMagic(): void
{
    makesMagic();
}

/** @param list<int> $numbers */
function callsBack(array $numbers, Told $told, string $file, \SplObjectStorage $kept): void
{
    usort($numbers, fn(int $a, int $b): int => $a <=> $b);
    array_map('Uses\half', $numbers);
    register_shutdown_function('Uses\half', 1);
    json_encode($told);
    serialize($told);
    unserialize($file);
    array_push($numbers, 1);
    spl_object_id($told);
    include $file;
    eval($file);
}

/** @param list<int> $list */
function callsClosures(array $list, callable $given, int $n): void
{
    $twice = fn(int $x): int => $x * 2;
    $thrice = function (int $x): int { return $x * 3; };
    $twice(1);
    $either = $n > 1 ? $twice : $thrice;
    $either(1);
    $other = $n > 2 ? $given : $twice;
    $other(1);
    $mapped = $n > 2 ? half(...) : $twice;
    $mapped(1);
    $thrice->__invoke(1);
    array_map($thrice, $list);
    (function () { return 1; })();
}

function callsLent(): void
{
    $twice = fn(int $x): int => $x * 2;
    $lent = &$twice;
    $twice(2);
}

function callsEither(bool $b): void
{
    if ($b) {
        $f = half(...);
    } else {
        $f = double(...);
    }
    $f(1);
    $g = $b ? half(...) : double(...);
    $g(1);
    $h = half(...);
    while ($b) {
        $h(1);
        $h = double(...);
    }
}

function classes(string $class, object $object, string $method): void
{
    new $class();
    new Absent(1);
    Absent::make();
    $class::make();
    Magic::$method();
    new ($object::class)();
    new Absent(Magic::MADE);
}

final class Sleeper
{
    public int $held = 1;

    /** @return list<string> */
    public function __sleep(): array
    {
        return ['held'];
    }
}

function sleeps(Sleeper $sleeper): string
{
    return serialize($sleeper);
}

/**
 * @param callable(int): int $by
 * @param string $label
 */
function scaled(int $of, $by = 'Uses\double', $label = 'Uses\half'): int
{
    return $by($of);
}

final class Scale
{
    /** @param callable $by */
    public function of(int $value, $by = 'Uses\Magic::real', ?callable $then = null): mixed
    {
        return $by($value);
    }
}

final class Repeated
{
    /** @param callable $by */
    public function of($by = 'Uses\double'): void {}

    /** @param callable $last */
    public function of($by, $of = 1, $last = 'Uses\half'): void {}
}
