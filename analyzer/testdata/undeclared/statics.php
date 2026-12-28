<?php

namespace Undeclared\Statics;

function thrown(int $k)
{
    static $n = 0;
    $got = $n;
    if ($k > 0) {
        $n = 'x';
        throw new \LogicException();
    }
    return $got;
}

function mayThrow(int $k)
{
    static $n = 0;
    $got = $n;
    $n = 'x';
    throws($k);
    $n = 1;
    return $got;
}

function throws(int $k): void
{
    if ($k > 0) {
        throw new \LogicException();
    }
}

function callsMayThrow()
{
    try {
        mayThrow(1);
    } catch (\LogicException) {
    }
    try {
        thrown(1);
    } catch (\LogicException) {
    }
    mayThrow(0);
    thrown(0);
}

function recursive(int $k)
{
    static $n = 0;
    $got = $n;
    $n = 'x';
    if ($k > 0) {
        recursive(min($k, 3) - 1);
    }
    $n = 1;
    return $got;
}

function recursiveThroughSort(array $values)
{
    static $n = 0;
    $got = $n;
    $n = 'x';
    usort($values, fn($x, $y) => count($values) > 1 ? recursiveThroughSort([1]) <=> 0 : 0);
    $n = null;
    return $got;
}

function assignedByReference()
{
    static $n = 0;
    $got = $n;
    $r = &$n;
    $r = 'x';
    return $got;
}

function callsAssignedByReference()
{
    assignedByReference();
    assignedByReference();
}

function capturedByReference()
{
    static $n = 0;
    $got = $n;
    return function () use (&$n) {
        $n = 'x';
    };
}

function callsCapturedByReference()
{
    capturedByReference()();
    capturedByReference();
}

function storedByReference()
{
    static $n = 0;
    $got = $n;
    $held = [&$n];
    return $held;
}

function callsStoredByReference()
{
    $held = storedByReference();
    $held[0] = 'x';
    storedByReference();
}

function &returnedByReference()
{
    static $n = 0;
    $got = $n;
    return $n;
}

function callsReturnedByReference()
{
    $n = &returnedByReference();
    $n = 'x';
    returnedByReference();
}

function keeps(&$value): void
{
    $GLOBALS['undeclared statics'] = &$value;
}

function handedOver()
{
    static $n = 0;
    $got = $n;
    keeps($n);
    return $got;
}

function callsHandedOver()
{
    handedOver();
    $GLOBALS['undeclared statics'] = 'x';
    handedOver();
}

final class Keeper
{
    public $kept;

    public function keep(&$value): void
    {
        $this->kept = &$value;
    }
}

function handedToUnknown($keeper)
{
    static $n = 0;
    $got = $n;
    $keeper->keep($n);
    return $got;
}

function callsHandedToUnknown()
{
    $keeper = new Keeper();
    handedToUnknown($keeper);
    $keeper->kept = 'x';
    handedToUnknown($keeper);
}

function handedToAnyCallable(callable $written)
{
    static $n = 0;
    $got = $n;
    $written($n);
    return $got;
}

function callsHandedToAnyCallable()
{
    $write = function (&$value) {
        $value = 'x';
    };
    handedToAnyCallable($write);
    handedToAnyCallable($write);
}

function namedByVariable(string $name)
{
    static $n = 0;
    $got = $n;
    $$name = 'x';
    return $got;
}

function callsNamedByVariable()
{
    namedByVariable('n');
    namedByVariable('n');
}

function extracted(array $values)
{
    static $n = 0;
    $got = $n;
    extract($values);
    return $got;
}

function callsExtracted()
{
    extracted(['n' => 'x']);
    extracted(['n' => 'x']);
}

function evaluated()
{
    static $n = 0;
    $got = $n;
    eval('$n = "x";');
    return $got;
}

function callsEvaluated()
{
    evaluated();
    evaluated();
}

function itemReferred()
{
    static $rows = [];
    $got = $rows;
    $values = [1, 2];
    foreach ($values as &$value) {
        $value++;
    }
    $rows = $values;
    $value = 'x';
    return $got;
}

function callsItemReferred()
{
    itemReferred();
    itemReferred();
}

function destructuredByReference()
{
    static $rows = [1];
    $got = $rows;
    [&$first] = $rows;
    $first = 'x';
    return $got;
}

function callsDestructuredByReference()
{
    destructuredByReference();
    destructuredByReference();
}

function itemLent($keeper)
{
    static $rows = null;
    static $made = null;
    static $lent = null;
    $got = $rows;
    $first = $made;
    $second = $lent;
    $item = &$rows['a'];
    $item = 5;
    keeps($made['b']);
    $keeper->keep($lent['c']);
    return $got;
}

function callsItemLent()
{
    $keeper = new Keeper();
    itemLent($keeper);
    $keeper->kept = 'x';
    $GLOBALS['undeclared statics'] = 'x';
    itemLent($keeper);
}

function shiftedOut(array $values)
{
    static $queue = [];
    static $copies = [];
    $got = $queue;
    $copied = $copies;
    foreach ($values as $value) {
        $queue[] = 1;
        array_push($queue, 'x');
    }
    $first = array_shift($queue);
    array_splice($queue, 0, 1, [null]);
    settype($copies, 'string');
    return $got;
}

function writtenByBuiltin(string $text)
{
    static $found = null;
    static $sorted = [3 => 'b', 1 => 'a'];
    $got = $found;
    $order = $sorted;
    preg_match('/./', $text, $found);
    sort($sorted);
    return $got;
}

function writtenInParts(string $key)
{
    static $items = [];
    static $text = 'abc';
    static $first, $second = 1.5;
    $got = $items;
    $letters = $text;
    $one = $first;
    $two = $second;
    $items["k$key"]['count'] = strlen($key);
    $items['list'][] = $key;
    $text[0] = 'x';
    $text .= $key;
    [$first, $second] = [$second, $first];
    foreach ([true, 2] as $first) {
        if ($key === '') {
            break;
        }
    }
    return $got;
}

function boundToStatement(\mysqli_stmt $statement)
{
    static $n = 0;
    $got = $n;
    mysqli_stmt_bind_result($statement, $n);
    return $got;
}

/** @param array<int, true> $items */
function fill(array &$items, int $k): void
{
    if ($k > 5) {
        throw new \RuntimeException();
    }
    $items[$k] = true;
}

function filledByCallee(int $k)
{
    static $items = null;
    $got = $items;
    $items = [];
    fill($items, $k);
    return $got;
}

function fillUntyped(array &$items, $k)
{
    $items[$k] = 'x';
}

function filledUntyped($k)
{
    static $items = [1];
    $got = $items;
    fillUntyped($items, $k);
    return $got;
}

function replace(array &$items): void
{
    $items[] = 1;
    $items = 'x';
    if (rand(0, 9) > 0) {
        throw new \RuntimeException();
    }
    $items = [];
}

function replacedByCallee()
{
    static $items = [];
    $got = $items;
    $items = [];
    try {
        replace($items);
    } catch (\RuntimeException) {
    }
    return $got;
}

function lendItem(array &$items): void
{
    $items[0] = 1;
    $GLOBALS['lent'] = &$items[0];
}

function lentByCallee()
{
    static $items = [1];
    $got = $items[0] ?? null;
    lendItem($items);
    return $got;
}

function last($v)
{
    static $last;
    $old = $last;
    $last = $v;
    return $old;
}

function callsLast()
{
    $first = last(1);
    $second = last('x');
    $third = last([1]);
    $fourth = last(1);
}

function removed(int $k)
{
    static $n = 0;
    static $items = ['a' => 1, 'b' => 2];
    $got = $n;
    $left = $items;
    unset($items['a']);
    if ($k > 5) {
        unset($n);
        $n = 'x';
        return $n;
    }
    $n = 1.5;
    return $got;
}

function counted(int $k)
{
    static $calls = 0;
    static $debug = false;
    static $made = null;
    static $first = null;
    $before = $calls;
    $calls++;
    $made ??= new \ArrayObject();
    if (!$first) {
        $first = $made;
    }
    if ($debug) {
        echo 'debug';
    }
    $kept = $made;
    return $first->count() + $before;
}

function handled(int $k)
{
    static $n = 0;
    $got = $n;
    try {
        $n = 'x';
        throws($k);
        $n = null;
    } catch (\LogicException $n) {
        $caught = $n;
    } finally {
        if ($k === 2) {
            $n = [];
        }
    }
    return $got;
}

function ended(int $k)
{
    static $n = 0;
    $got = $n;
    while (true) {
        $n = $n === 0 ? 'x' : 0;
        if ($k-- < 1) {
            return $got;
        }
        $n = 1.5;
        if ($k > 3) {
            throw new \LogicException();
        }
    }
}

function givenAnything($value)
{
    static $n = 0;
    $got = $n;
    $n = $value;
    return $got;
}

/**
 * @template T
 * @param T $value
 * @return T
 */
function templated($value)
{
    static $values = [];
    $got = $values;
    $values[] = $value;
    return $got[0] ?? $value;
}

function callsTemplated()
{
    templated(1);
    templated('x');
}

class Base
{
    public function shared()
    {
        static $n = 0;
        $got = $n;
        $n = $this->made();
        return $got;
    }

    public static function sharedLate()
    {
        static $n = null;
        $got = $n;
        $n = new static();
        return $got;
    }

    private function own()
    {
        static $n = 0;
        $got = $n;
        $n = $this::class;
        return $got;
    }

    public function callsOwn()
    {
        return $this->own();
    }

    public function made()
    {
        return 1;
    }
}

class Derived extends Base
{
    public function made()
    {
        return 'x';
    }
}

function callsInherited()
{
    $derived = new Derived();
    $base = new Base();
    $derived->shared();
    $first = $base->shared();
    $second = $base->shared();
    Derived::sharedLate();
    $late = Base::sharedLate();
    $later = Derived::sharedLate();
    $derived->callsOwn();
    $own = $base->callsOwn();
}

trait Remembers
{
    public function remembered()
    {
        static $n = 0;
        $got = $n;
        $n = self::class;
        return $got;
    }
}

final class First
{
    use Remembers;
}

final class Second
{
    use Remembers;
}

function callsRemembered()
{
    (new First())->remembered();
    $first = (new First())->remembered();
    $second = (new Second())->remembered();
}

function inClosure()
{
    $count = function () {
        static $n = 0;
        static $unwritten = 5;
        $got = $n;
        $kept = $unwritten;
        $n = 'x';
        return $got;
    };
    $count();
    return $count();
}

function destructuredInClosure()
{
    $count = function () {
        static $rows = [1];
        static $debug = false;
        $got = $rows;
        [&$first] = $rows;
        $first = 'x';
        if ($debug) {
            echo 'debug';
        }
        return $got;
    };
    $count();
    return $count();
}

function &generated()
{
    static $n = 0;
    $got = $n;
    yield $n;
}

function callsGenerated()
{
    foreach (generated() as &$value) {
        $value = 'x';
    }
    foreach (generated() as $value) {
    }
}
