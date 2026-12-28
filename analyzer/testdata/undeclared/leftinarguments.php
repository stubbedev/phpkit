<?php

namespace Undeclared\LeftInArguments;

use ArrayAccess;
use RuntimeException;

function untouched(&$value)
{
    return $value === 1;
}

function replaced(&$value)
{
    $value = 'new';
}

function maybeReplaced(&$value, $replace)
{
    if ($replace) {
        $value = 'new';
    }
}

function returnsEarly(&$value, $stop)
{
    $value = 1.5;
    if ($stop) {
        return;
    }
    $value = 'late';
}

function stepped(&$offset, $length, $text)
{
    while ($offset < $length && $text[$offset] === ' ') {
        ++$offset;
    }
}

function filled(&$items, $key)
{
    $items[$key] = true;
}

function appended(&$items)
{
    $items[] = 'last';
}

function emptied(&$items)
{
    unset($items['k']);
}

function handedDown(&$offset, $text)
{
    stepped($offset, 9, $text);
    stepped($offset, 9, $text);
}

function repeated(&$value, $times)
{
    if ($times > 0) {
        $value = [$value];
        repeated($value, $times - 1);
    }
}

function throwsMidway(&$value)
{
    $value = 'midway';
    throwing();
    $value = 1;
}

function throwing()
{
    throw new RuntimeException('no');
}

function alwaysThrows(&$value)
{
    $value = 'left';
    throw new RuntimeException('no');
}

function keptGlobally(&$value)
{
    $GLOBALS['leftInArguments'] = &$value;
}

function writesGlobally()
{
    $GLOBALS['leftInArguments'] = 'later';
}

function keptInGlobal(&$value)
{
    global $leftInArguments;
    $leftInArguments = [&$value];
}

function writesInGlobal()
{
    global $leftInArguments;
    $leftInArguments[0] = 'later';
}

function keptInStatic(&$value, $write)
{
    static $kept = [];
    if ($write) {
        $kept[0] = 'later';
    } else {
        $kept[0] = &$value;
    }
}

function keptByClosure(&$value)
{
    return function () use (&$value) {
        $value = 'later';
    };
}

function &returnedByReference(&$value)
{
    return $value;
}

function itemReferred(&$value)
{
    $value['k'] = &$GLOBALS['leftInItem'];
}

function writesItem()
{
    $GLOBALS['leftInItem'] = 'later';
}

function itemsReferred(&$items)
{
    foreach ($items as &$item) {
        $item = 'each';
    }
}

function itemLent(&$items)
{
    replaced($items['k']);
}

function rebound(&$value)
{
    $other = 'other';
    $value = &$other;
    $value = 'unseen';
}

function boundTo(&$value)
{
    $other = &$value;
    $other = 'through';
}

function unsetFirst(&$value)
{
    unset($value);
    $value = 'unseen';
}

function named(&$value, $name)
{
    $$name = 'named';
}

function extracted(&$value, $values)
{
    extract($values);
}

function included(&$value)
{
    eval('$value = "evaluated";');
}

function destructured(&$value)
{
    [$value, $rest] = ['first', 2];
}

function looped(&$value)
{
    foreach (['a', 'b'] as $value) {
    }
}

function bySwap(&$first, &$second)
{
    $second = 'second';
    $first = 1;
    $second = 'last';
}

function handedToUnknown(&$value, $callable)
{
    $callable($value);
}

function handedToKeeper(&$value)
{
    keptGlobally($value);
    $value = 5;
}

function handedToBuiltin(&$value)
{
    settype($value, 'string');
}

function matched(&$found)
{
    preg_match('/a/', 'a', $found);
}

function generated(&$value)
{
    $value = 'generated';
    yield 1;
}

function defaulted($first, &$value = null)
{
    $value = $first ? 1 : 'default';
}

function runs(&$value, $callable)
{
    $value = 1;
    $callable();
}

final class Offsets implements ArrayAccess
{
    public $own = 1;

    public function offsetExists($offset): bool
    {
        return true;
    }

    public function offsetGet($offset): mixed
    {
        return ' ';
    }

    public function offsetSet($offset, $value): void
    {
    }

    public function offsetUnset($offset): void
    {
    }
}

class Counting
{
    public function given(&$value)
    {
        static $times = null;
        $value = $times;
        $times = $this->next();
    }

    public function next()
    {
        return 1;
    }
}

final class CountingWords extends Counting
{
    public function next()
    {
        return 'word';
    }
}

class Methods
{
    public $held = 1;

    private static function privately(&$value)
    {
        $value = 'private';
    }

    public function open(&$value)
    {
        $value = 'open';
    }

    private function keeps(&$value)
    {
        $this->held = &$value;
    }

    final public function counts(&$value)
    {
        $value = $this->count();
    }

    public function count()
    {
        return 1;
    }

    public function calls()
    {
        $static = 1;
        self::privately($static);
        $private = $static;
        $given = 1;
        $this->open($given);
        $opened = $given;
        $lent = 1;
        $this->keeps($lent);
        $before = $lent;
        $this->held = 'later';
        $after = $lent;
        $own = 1;
        $this->counts($own);
        $counted = $own;

        return [$private, $opened, $before, $after, $counted];
    }

    public function counted()
    {
        $value = 'none';
        $this->counts($value);

        return $value;
    }
}

final class Overriding extends Methods
{
    public function open(&$value)
    {
        $value = ['overridden'];
    }

    public function count()
    {
        return [1];
    }
}

function calls($unknown, $text)
{
    $one = 1;
    untouched($one);
    $kept = $one;
    $object = new Offsets();
    untouched($object);
    $sameObject = $object;
    replaced($unknown);
    $new = $unknown;
    replaced($absent);
    $created = $absent;
    untouched($missing);
    $stillMissing = $missing;
    $two = 2;
    maybeReplaced($two, $text === '');
    $either = $two;
    $three = 3;
    returnsEarly($three, $text === '');
    $early = $three;
    $offset = 0;
    stepped($offset, 3, $text);
    $steps = $offset;
    $largest = PHP_INT_MAX;
    ++$largest;
    stepped($largest, 1, $text);
    $overflown = $largest;
    $down = 0;
    handedDown($down, $text);
    $twice = $down;
    $options = ['k' => 1];
    filled($options, 'x');
    $withKey = $options;
    $none = null;
    filled($none, 'x');
    $madeArray = $none;
    $list = [1, 2];
    appended($list);
    $longer = $list;
    $shape = ['k' => 1, 'l' => 2];
    emptied($shape);
    $fewer = $shape;
    $access = new Offsets();
    filled($access, 'x');
    $stillObject = $access;
    $nested = 1;
    repeated($nested, 2);
    $deeper = $nested;
    destructured($two);
    $first = $two;
    looped($three);
    $last = $three;
    handedToBuiltin($one);
    $converted = $one;
    matched($matches);
    $groups = $matches;
    defaulted(0, $default);
    $chosen = $default;
    $left = 1;
    $right = 1;
    bySwap($left, $right);
    $swapped = [$left, $right];
}

function leaks($text)
{
    $a = 1;
    keptGlobally($a);
    writesGlobally();
    $global = $a;
    $b = 1;
    keptInGlobal($b);
    writesInGlobal();
    $inGlobal = $b;
    $c = 1;
    keptInStatic($c, false);
    keptInStatic($c, true);
    $static = $c;
    $d = 1;
    $closure = keptByClosure($d);
    $closure();
    $captured = $d;
    $e = 1;
    $reference = &returnedByReference($e);
    $reference = 'later';
    $returned = $e;
    $f = ['k' => 1];
    itemReferred($f);
    writesItem();
    $item = $f['k'];
    $g = [1, 2];
    itemsReferred($g);
    $each = $g;
    $h = ['k' => 1];
    itemLent($h);
    $lentItem = $h['k'];
    $i = 1;
    rebound($i);
    $unseen = $i;
    $j = 1;
    boundTo($j);
    $through = $j;
    $k = 1;
    unsetFirst($k);
    $unbound = $k;
    $l = 1;
    named($l, 'value');
    $byName = $l;
    $m = 1;
    extracted($m, ['value' => 'extracted']);
    $fromArray = $m;
    $n = 1;
    included($n);
    $evaluated = $n;
    $o = 1;
    bySwap($o, $o);
    $same = $o;
    $p = 1;
    handedToUnknown($p, function (&$given) {
        $given = 'unknown';
    });
    $unknown = $p;
    $q = 1;
    handedToKeeper($q);
    $assigned = $q;
    writesGlobally();
    $overwritten = $q;
    $r = 1;
    $generator = generated($r);
    $notYet = $r;
    foreach ($generator as $step) {
    }
    $generated = $r;
}

function aliased($text)
{
    $one = 1;
    $write = function () use (&$one) {
        $one = 'closure';
    };
    runs($one, $write);
    $written = $one;
    $two = 1;
    $other = &$two;
    replaced($two);
    $seen = $other;
    $three = 1;
    replaced($three, $three = 5);
    $later = $three;
    $four = [1];
    $part = &$four[0];
    untouched($four);
    $part = 'later';
    $shared = $four[0];
}

function caught($text)
{
    $value = 1.5;
    try {
        throwsMidway($value);
    } catch (RuntimeException $e) {
        $inCatch = $value;
    }
    $after = $value;
    $other = 1.5;
    try {
        alwaysThrows($other);
        $never = $other;
    } finally {
        $inFinally = $other;
    }
}

function throwsInStatic($first)
{
    static $held = 1.5;
    $before = $held;
    if ($first) {
        throwsMidway($held);
    }

    return $before;
}

function bumped(&$count)
{
    ++$count;
}

function atTheEdge($text)
{
    $most = PHP_INT_MAX;
    bumped($most);
    $beyond = $most;
    $few = 1;
    bumped($few);
    $more = $few;
    $text = 'x';
    $own = 1;
    $step = function () use (&$own) {
        bumped($own);
    };
    $step();
    $throughClosure = $own;
}

final class Dropped
{
    public $write;

    public function __destruct()
    {
        ($this->write)();
    }
}

function destroys($text)
{
    $value = new Dropped();
    $value->write = function () use (&$value) {
        $value = 'destroyed';
    };
    replaced($value);
    $left = $value;
}

function passesOn(&$items, $callable)
{
    filled($items, 'x');
    $own = $items;
    runs($items, $callable);
    $run = $items;
}

function givesStatics($text)
{
    (new CountingWords())->given($first);
    (new CountingWords())->given($word);
    $words = $word;
    (new Counting())->given($number);
    (new Counting())->given($number);
    $numbers = $number;
}

givesStatics('x');
calls(null, '  x');
leaks('x');
aliased('x');
try {
    caught('x');
} catch (RuntimeException) {
}
try {
    throwsInStatic(true);
} catch (RuntimeException) {
}
$thrownInStatic = throwsInStatic(false);
atTheEdge('x');
destroys('x');
$passed = [];
passesOn($passed, function () use (&$passed) {
    $passed = 'outside';
});
$atFileLevel = 1;
replaced($atFileLevel);
$fileLevel = $atFileLevel;
$methods = (new Methods())->calls();
$overriding = (new Overriding())->calls();
$counted = (new Methods())->counted();
$overridden = (new Overriding())->counted();
