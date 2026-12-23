<?php

namespace Narrowedmixed;

class Bag
{
    /** @param array<string, mixed> $p */
    public function __construct(public array $p = [])
    {
    }

    public function get(): mixed
    {
        return $this->p;
    }
}

/** @param array<string, int> $a */
function takes(array $a): void
{
    echo count($a);
}

function explicit(mixed $m): void
{
    if (is_array($m)) {
        new Bag($m);
        takes($m);
        foreach ($m as $k => $v) {
            echo strlen($k);
        }
    }
    new Bag((array) $m);
    if (is_iterable($m)) {
        foreach ($m as $k => $v) {
            echo strlen($k);
        }
    }
}

function implicit($m): void
{
    if (is_array($m)) {
        new Bag($m);
        takes($m);
        foreach ($m as $k => $v) {
            echo strlen($k), strlen($v);
        }
    }
    new Bag((array) $m);
}

function decoded(string $c): void
{
    $j = json_decode($c, true);
    if (!is_array($j)) {
        return;
    }
    new Bag($j);
    new Bag((array) json_decode($c, true));
}

function host(Bag $b, ?string $o): void
{
    $h = $o ?: $b->get() ?: $b->get();
    echo trim($h);
    $r = $b->get();
    if ($o) {
        $r = parse_url($r);
        if (isset($r['path'])) {
            $r = $r['path'];
        }
    }
    $r .= 'x';
    echo $r;
}

/** @param callable $c */
function cb($c, bool $b): string
{
    $class = is_string($c[0]) ? $c[0] : $c[0]::class;
    $r = [1];
    $w = [];
    $e = [];
    stream_select($r, $w, $e, 0, $b ? 0.2 * 1E6 : 0);
    return "{$class}@{$c[1]}";
}

/** @param array<mixed> $l */
function lists(array $l, mixed $m): void
{
    print_r(array_unique([...$l, ...$l]));
    print_r(array_unique($l));
    if (is_array($m) && array_is_list($m)) {
        print_r(array_unique([...$m, 1]));
    }
}

/**
 * @template T
 * @param T $c
 * @param (\Closure(int): \Throwable)|\Throwable $e
 */
function thr($c, $e = 'RuntimeException'): void
{
    if ($e instanceof \Closure) {
        $e = $e(1);
    }
    if (is_string($e) && class_exists($e)) {
        $e = new $e('x');
    }
    throw is_string($e) ? new \RuntimeException($e) : $e;
}

/** @param array<int|string, string>|(callable(): int)|string $callback */
function many($callback): void
{
    if (is_array($callback) && !is_callable($callback)) {
        takes($callback);
    }
}

function vals(?iterable $values): void
{
    if (is_array($values)) {
        $values = array_values($values);
        $callback = static fn () => $values;
    } elseif ($values instanceof \Traversable) {
        $callback = static function () use ($values) {
            static $valueCache;

            return $valueCache ??= iterator_to_array($values, false);
        };
    } else {
        $callback = null;
    }
    completes($callback);
}

/** @param (callable(string): list<string>)|null $c */
function completes(?callable $c): void
{
    var_dump($c);
}
