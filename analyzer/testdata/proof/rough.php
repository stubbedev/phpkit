<?php

declare(strict_types=1);

namespace Rough;

interface Animal
{
    public function name(): string;
}

class Dog implements Animal
{
    public function name(): string
    {
        return 'dog';
    }

    public function bark(): string
    {
        return 'woof';
    }
}

class Cat implements Animal
{
    public function name(): string
    {
        return 'cat';
    }
}

/** @param list<Animal> $animals */
function addCat(array &$animals): void
{
    $animals[] = new Cat();
}

function dogsByReference(): string
{
    $dogs = [new Dog()];
    addCat($dogs);
    return $dogs[1]->bark();
}

/** @template T */
final class Bag
{
    /** @var list<T> */
    public array $items = [];

    /** @param T $item */
    public function add(mixed $item): void
    {
        $this->items[] = $item;
    }
}

/** @param Bag<Animal> $bag */
function fill(Bag $bag): void
{
    $bag->add(new Cat());
}

function variance(): string
{
    /** @var Bag<Dog> $bag */
    $bag = new Bag();
    fill($bag);
    return $bag->items[0]->bark();
}

class Loose
{
    /** @var array<string, int> */
    public array $counts = [];

    public function count(string $key): int
    {
        $this->counts[$key]++;
        return $this->counts[$key];
    }
}

function firstCount(): int
{
    return (new Loose())->count('a');
}

/** @param array{name: string} $user */
function nameOf(array $user): string
{
    return $user['name'];
}

/** @return array{name: string} */
function decoded(string $json): array
{
    return json_decode($json, true);
}

function shapeBroken(): string
{
    return nameOf(decoded('[]'));
}

function narrowedByIsset(array $row): string
{
    if (isset($row['a'])) {
        return $row['a'];
    }
    return '';
}

function emptyString(string $s): string
{
    if ($s) {
        return $s[1];
    }
    return '';
}

function parsed(string $url): string
{
    return parse_url($url)['host'];
}

function firstOf(string $s): string
{
    preg_match('/(\d+)/', $s, $m);
    return $m[1];
}

function lookup(): string
{
    $map = ['a' => 'b'];
    $key = 'c';
    return $map[$key];
}

function sumOf(string $a): int
{
    return $a + 1;
}

function numericText(string $a): float
{
    return $a * 1.5;
}

function comparedNull(?string $s): int
{
    if ($s == '') {
        return strlen($s);
    }
    return 0;
}

function falsy(?string $s, bool $b): int
{
    if ($s !== null || $b) {
        return strlen($s);
    }
    return 0;
}

function loopNull(): int
{
    $last = null;
    foreach ([] as $item) {
        $last = $item;
    }
    return strlen($last);
}

/** @param array<string> $items */
function lastKey(array $items): string
{
    return $items[array_key_last($items)];
}

/** @param array<string> $items */
function poppedText(array $items): int
{
    return strlen(array_pop($items));
}

/** @param array<string, string> $items */
function filtered(array $items): string
{
    return array_filter($items)['a'];
}

/** @param array<string> $items */
function mappedKeys(array $items): string
{
    $kept = array_filter($items, fn(string $i): bool => $i !== 'a');
    return $kept[0];
}

abstract class Model
{
    public static function make(): static
    {
        return new static();
    }
}

final class User extends Model
{
    public function __construct(public string $name)
    {
    }
}

function madeUser(): Model
{
    return User::make();
}

class ParentInit
{
    /** @var list<int> */
    protected array $rows;

    public function __construct()
    {
        $this->rows = [];
    }

    public function total(): int
    {
        return count($this->rows);
    }
}

class ChildInit extends ParentInit
{
    public function __construct()
    {
    }
}

function withoutParent(): int
{
    return (new ChildInit())->total();
}

final class Cycle
{
    public ?Cycle $next = null;
    public int $n = 0;
}

function walk(Cycle $c): int
{
    while ($c->next !== null) {
        $c = $c->next;
    }
    return $c->next->n;
}

/** @param callable(string): int $f */
function applied(callable $f): int
{
    return $f('a');
}

function wrongCallable(): int
{
    return applied('strtoupper');
}

function arityCallable(): int
{
    return applied(fn(string $a, string $b): int => 1);
}

function byName(object $o, string $m): string
{
    return $o->$m();
}

function stringified(array $a): string
{
    return 'x' . $a;
}

function objectText(object $o): string
{
    return "$o";
}

function closedResource(): string
{
    $h = fopen('php://memory', 'r+');
    fclose($h);
    return fgets($h);
}

function generatorReturn(): int
{
    $g = (function () {
        yield 1;
        return 2;
    })();
    return $g->getReturn();
}

function closedGenerator(): int
{
    $g = (function () {
        yield 1;
    })();
    foreach ($g as $v) {
    }
    foreach ($g as $v) {
        return $v;
    }
    return 0;
}

function tooDeep(): string
{
    return json_encode(NAN);
}

function unpackKeys(): int
{
    return max(...[]);
}

function negativeOffset(string $s): string
{
    return $s[-2];
}

function dateParts(string $d): int
{
    [$y, $m] = array_map(intval(...), explode('-', $d));
    return $m;
}

/** @param non-empty-string $s */
function needsText(string $s): string
{
    return $s[0];
}

function trimmed(string $s): string
{
    if ($s === '') {
        return '';
    }
    return needsText(trim($s));
}

function enumCase(string $name): string
{
    return constant(Level::class . '::' . $name)->value;
}

enum Level: string
{
    case Low = 'low';

    public function next(): self
    {
        return match ($this) {
            self::Low => throw new \DomainException(''),
        };
    }
}

function nextLevel(): Level
{
    return Level::Low->next();
}

function wrongUnion(int|string $x): string
{
    if (!is_int($x)) {
        return $x;
    }
    return $x;
}

function weekday(int $n): string
{
    return ['mon', 'tue'][$n];
}

function assigned(): string
{
    $a = [];
    $a['x']['y'] = 1;
    return $a['x']['z'];
}

function weakMap(\WeakMap $map, object $o): int
{
    return $map[$o];
}

function nested(): int
{
    $x = 'text';
    $f = function () use ($x): int {
        return $x;
    };
    return $f();
}

function closedKnown(): string
{
    $h = fopen('php://memory', 'r+');
    if ($h === false) {
        return '';
    }
    $id = get_resource_type($h);
    fclose($h);
    $type = get_resource_type($h);
    return $id . $type . (string) fgets($h);
}
