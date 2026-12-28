<?php

namespace Undeclared\CertainKinds;

final class Magic implements \ArrayAccess, \Countable
{
    private $held = [];

    public function __get($name)
    {
        return $name;
    }

    public function __call($name, $arguments)
    {
        return $arguments;
    }

    public function __invoke()
    {
        return 1;
    }

    public function __toString(): string
    {
        return '';
    }

    public function count(): int
    {
        return 0;
    }

    public function offsetExists(mixed $offset): bool
    {
        return isset($this->held[$offset]);
    }

    public function offsetGet(mixed $offset): mixed
    {
        return $this->held[$offset] ?? null;
    }

    public function offsetSet(mixed $offset, mixed $value): void
    {
        $this->held[$offset] = $value;
    }

    public function offsetUnset(mixed $offset): void
    {
        unset($this->held[$offset]);
    }
}

function takesArray(array $rows) {}

function takesIterable(iterable $rows) {}

function takesCallable(callable $call) {}

function takesCountable(\Countable $counted) {}

function takesNullable(?\Countable $counted) {}

function takesEither(array|\Countable $counted) {}

function called($x)
{
    $x->getName();
    $object = $x;
    $isArray = is_array($x);
    $isNull = $x === null;
    $isScalar = is_scalar($x);
    $isCallable = is_callable($x);
    $isCountable = is_countable($x);
    $isIterable = is_iterable($x);
    $text = (string) $x;
    $x->getName();
    $same = $x;
}

function falsy($x)
{
    $x->getName();
    $negated = !$x;
    $cast = (bool) $x;
    $or = $x ?: null;
    if (!$x) {
        $empty = $x;
        $stillObject = is_object($x);
    } else {
        $full = $x;
    }
    $joined = $x;
}

function truthyFirst($x)
{
    if ($x) {
        $x->getName();
        $object = $x;
        $isArray = is_array($x);
    }
    $either = $x;
}

function oneBranch($x, $flag)
{
    if ($flag) {
        $x->getName();
    }
    $either = $x;
}

function nullsafe($x)
{
    $x?->getName();
    $either = $x;
}

function usedAsArray($x)
{
    $x->getName();
    $item = $x['a'] ?? null;
    $x['a'] = 1;
    $written = $x;
    $isArray = is_array($x);
}

function invoked($x)
{
    $x->getName();
    $result = $x();
    $member = $x->anything;
    $left = $x;
}

function replaced($x)
{
    $x->getName($x = []);
    $array = $x;
}

function referred($x)
{
    $r = &$x;
    $x->getName($r = 'text');
    $r = [];
    $array = $x;
    $isArray = is_array($x);
}

function captured($x)
{
    $change = function () use (&$x) { $x = []; };
    $x->getName();
    $change();
    $array = $x;
    $isArray = is_array($x);
}

function caught($x)
{
    try {
        $x->getName();
        $object = $x;
    } catch (\Error) {
        $refused = $x;
    }
    $either = $x;
}

function rows($x)
{
    takesArray($x);
    $rows = $x;
    $isObject = is_object($x);
    $isArray = is_array($x);
    $filled = $x ?: null;
    foreach ($x as $key => $value) {
        $shownKey = $key;
    }
    $sum = $x + ['b' => 1];
    $x[] = 1;
    $added = $x;
    $isEmpty = !$x;
}

function parameters($iterable, $callable, $countable, $nullable, $either)
{
    takesIterable($iterable);
    $shownIterable = $iterable;
    $iterableNull = $iterable === null;
    takesCallable($callable);
    $shownCallable = $callable;
    $callableText = is_string($callable);
    takesCountable($countable);
    $shownCountable = $countable;
    $countableArray = is_array($countable);
    takesNullable($nullable);
    $shownNullable = $nullable;
    $nullableArray = is_array($nullable);
    takesEither($either);
    $shownEither = $either;
    $eitherText = is_string($either);
}

function leftOver($x)
{
    if ($x === null || is_scalar($x) || is_array($x) || is_resource($x)) {
        return;
    }
    $isObject = is_object($x);
}

$falsy = new \SimpleXMLElement('<a/>');
$magic = new Magic();
$closure = function () { return 1; };
foreach ([$falsy, $magic] as $object) {
    called($object);
    falsy($object);
    truthyFirst($object);
    oneBranch($object, true);
    nullsafe($object);
    captured($object);
    caught($object);
}
replaced($magic);
referred($magic);
truthyFirst(null);
truthyFirst([]);
oneBranch([], false);
nullsafe(null);
usedAsArray($magic);
invoked($magic);
caught('text');
caught(null);
rows([]);
rows(['a' => null]);
parameters([], 'strlen', $magic, null, []);
parameters(new \ArrayIterator([]), $closure, $magic, $magic, $magic);
parameters([1], [$magic, 'certainlyCalled'], $magic, $magic, [1]);
leftOver($magic);
$file = fopen('php://memory', 'r');
fclose($file);
leftOver($file);
