<?php

namespace Calls;

/**
 * @param array<int, int> $ints
 * @param array<int, object> $objects
 * @param array<int, null> $nulls
 * @param array<int, non-empty-string> $texts
 * @param list<positive-int> $positive
 * @param array{} $none
 */
function filters(array $ints, array $objects, array $nulls, array $texts, array $positive, array $none, array $any): void
{
    array_filter($ints);
    array_filter($objects);
    array_filter($nulls);
    array_filter($texts);
    array_filter($positive);
    array_filter($none);
    array_filter($any);
    array_filter([]);
    array_filter($objects, 'is_object');
    array_filter(array: $objects);
    array_filter([0, 1]);
}

function prints(mixed $v, bool $b): void
{
    print_r($v);
    $a = print_r($v);
    $a = print_r($v, true);
    $a = print_r($v, false);
    $a = print_r($v, $b);
    echo var_export($v);
    $a = var_export(value: $v);
    $a = var_export(return: true, value: $v);
    $a = highlight_string('x');
    define('CALLS_X', 1, true);
}

/** @return list<int> */
function numbers(): array
{
    return [1];
}

/** @return list<int> */
function &referenced(): array
{
    static $a = [1];

    return $a;
}

class Holder
{
    /** @var list<int> */
    public array $list = [];
    /** @var list<int> */
    public static array $shared = [];
    public ?Holder $next = null;

    /** @return list<int> */
    public function items(): array
    {
        return $this->list;
    }

    /** @return list<int> */
    public function &refItems(): array
    {
        return $this->list;
    }

    /** @param list<int> $a */
    public function take(array &$a): void
    {
    }

    /** @return list<int> */
    public static function made(): array
    {
        return [];
    }
}

function references(Holder $h, ?Holder $maybe): void
{
    $x = [1];
    end($x);
    end(numbers());
    end(referenced());
    end($h->list);
    end($h->items());
    end($h->refItems());
    end(Holder::made());
    end(Holder::$shared);
    end($h->next->list);
    end($maybe?->list);
    array_pop([1, 2]);
    array_pop($x ?: []);
    $h->take($h->items());
    $h->take($x);
    reset($nested['a']['b']);
    preg_match('/a/', 'a', $m);
    array_multisort([2, 1], SORT_ASC);
    next($y = [1]);
    current(numbers());
    shuffle(array: numbers());
    $f = function (array &$z): void {};
    $f([1]);
    $f(numbers());
}
