<?php

namespace Undeclared\Returns;

function total($items)
{
    $n = 0;
    foreach ($items as $i) {
        $n++;
    }

    return $n;
}

function factorial($n)
{
    return $n <= 1 ? 1 : $n * factorial($n - 1);
}

function untilA($n)
{
    if ($n > 3) {
        return 'a';
    }

    return untilA($n + 1);
}

function forever($n)
{
    if ($n > 2) {
        throw new \LogicException();
    }

    return forever($n + 1);
}

function deepening($n)
{
    if ($n > 3) {
        return [];
    }

    return [deepening($n + 1)];
}

function isEven($n)
{
    return $n <= 0 ? true : isOdd($n - 1);
}

function isOdd($n)
{
    return $n <= 0 ? 'odd' : isEven($n - 1);
}

function silent()
{
    $said = 1;
}

function refuses()
{
    throw new \RuntimeException('no');
}

function early($n)
{
    if ($n > 1) {
        return;
    }
    if ($n) {
        return 'some';
    }
}

function loose($x)
{
    if ($x == 'one') {
        return $x;
    }
    if ($x == 0) {
        return [$x];
    }

    return 1.5;
}

function incremented($text)
{
    $value = 'z';
    $value++;
    $other = '9';
    $other++;
    $none = null;
    $none++;

    return [$value, $other, $none];
}

function decremented($text)
{
    $still = null;
    $still--;

    return $still;
}

function stepped($any)
{
    $any++;

    return $any;
}

function steppedDown($any)
{
    $any--;

    return $any;
}

function throughReference($n)
{
    $value = 1;
    $alias = &$value;
    $alias = 'changed';
    if ($n) {
        return $value;
    }
    $list = [1, 2];
    foreach ($list as &$item) {
        $item = "$item";
    }
    unset($item);

    return $list;
}

function setText(&$target)
{
    $target = 'text';

    return $target;
}

function writtenByCallee()
{
    $target = 1;
    setText($target);

    return $target;
}

function finallyWins($n)
{
    try {
        if ($n) {
            return 1;
        }
        throw new \LogicException();
    } catch (\LogicException $e) {
        return 'caught';
    } finally {
        if ($n == 2) {
            return null;
        }
    }
}

function finallyWrites()
{
    $x = 1;
    try {
        return $x;
    } finally {
        $x = 'late';
    }
}

function generated($n)
{
    if ($n) {
        return 'empty';
    }
    yield 'a' => 1;
    yield 2.5;

    return $n;
}

function delegated()
{
    $last = yield from generated(0);

    return [$last];
}

function counted()
{
    static $calls = 0;
    $calls++;
    if ($calls > 2) {
        $calls = 'many';
    }

    return $calls === 'many' ? [] : $calls;
}

/** @return int */
function documented($n)
{
    return $n ? 1 : 2;
}

function declaredOnly($n): ?int
{
    return $n ? 1 : null;
}

if (\PHP_VERSION_ID > 1) {
    function twice()
    {
        return 1;
    }
} else {
    function twice()
    {
        return 'other';
    }
}

class Base
{
    public $tag;

    public function open()
    {
        return 1;
    }

    final public function closed()
    {
        return $this->hidden();
    }

    private function hidden()
    {
        return ['base'];
    }

    public function itself()
    {
        return $this;
    }

    public static function make()
    {
        return new static();
    }

    public static function kind()
    {
        return 1;
    }

    public static function late()
    {
        return static::kind();
    }

    public static function early()
    {
        return self::kind();
    }

    final public function opened()
    {
        return $this->open();
    }

    public function __get($name)
    {
        return $name;
    }

    public function __call($name, $arguments)
    {
        return $arguments;
    }

    public function unknown()
    {
        return $this->missing;
    }

    public function forwarded()
    {
        return $this->nothing(1);
    }
}

class Child extends Base
{
    public function open()
    {
        return 'child';
    }

    public static function kind()
    {
        return 'child';
    }

    public function fromParent()
    {
        return parent::open();
    }

    private function hidden()
    {
        return 1;
    }

    public function own()
    {
        return $this->hidden();
    }
}

final class Leaf extends Child
{
    public function numbered()
    {
        return 1;
    }
}

trait Shared
{
    final public function named()
    {
        return self::class;
    }

    private function counted()
    {
        return $this->amount();
    }

    final public function amounts()
    {
        return $this->counted();
    }
}

final class Few
{
    use Shared;

    private function amount()
    {
        return 1;
    }
}

final class Many
{
    use Shared;

    private function amount()
    {
        return ['many'];
    }
}

function outside(Base $base, Child $child, Leaf $leaf)
{
    $open = $base->open();
    $closed = $child->closed();
    $hidden = $base->hidden();
    $opened = $base->opened();
    $itself = (new Child())->itself();
    $made = Child::make();
    $late = Child::late();
    $first = Child::early();
    $parent = (new Child())->fromParent();
    $own = (new Child())->own();
    $exact = (new Child())->open();
    $leafOpen = $leaf->open();
    $numbered = $leaf->numbered();
    $got = (new Base())->unknown();
    $called = (new Base())->forwarded();
    $few = (new Few())->amounts();
    $many = (new Many())->amounts();
    $named = (new Many())->named();

    return [$open, $closed, $hidden, $opened, $itself, $made, $late, $first, $parent, $own, $exact, $leafOpen, $numbered, $got, $called, $few, $many, $named];
}

function givesTotal()
{
    $total = total([1, 2]);

    return $total;
}

function givesFactorial()
{
    $factorial = factorial(5);

    return $factorial;
}

function givesUntilA()
{
    $untilA = untilA(1);

    return $untilA;
}

function givesDeepening()
{
    $deepening = deepening(0);

    return $deepening;
}

function givesEven()
{
    $even = isEven(3);

    return $even;
}

function givesSilent()
{
    $silent = silent();

    return $silent;
}

function givesEarly()
{
    $early = [early(0), early(1), early(2)];

    return $early;
}

function givesLoose()
{
    $loose = [loose('one'), loose('0'), loose('two')];

    return $loose;
}

function givesIncremented()
{
    $incremented = incremented('x');

    return $incremented;
}

function givesDecremented()
{
    $decremented = decremented('x');

    return $decremented;
}

function givesReference()
{
    $reference = throughReference(1);

    return $reference;
}

function givesReferenced()
{
    $referenced = throughReference(0);

    return $referenced;
}

function givesWritten()
{
    $written = writtenByCallee();

    return $written;
}

function givesFinally()
{
    $finally = [finallyWins(0), finallyWins(1), finallyWins(2)];

    return $finally;
}

function givesWrites()
{
    $writes = finallyWrites();

    return $writes;
}

function givesCounted()
{
    $counted = [counted(), counted(), counted(), counted()];

    return $counted;
}

function givesDocumented()
{
    $documented = documented(1);

    return $documented;
}

function givesDeclared()
{
    $declared = declaredOnly(0);

    return $declared;
}

function givesTwice()
{
    $twice = twice();

    return $twice;
}

/** @param mixed $any */
function givesStepped($any)
{
    $up = stepped($any);

    return $up;
}

/** @param mixed $any */
function givesSteppedDown($any)
{
    $down = steppedDown($any);

    return $down;
}

function givesGenerated()
{
    $generated = generated(0);
    foreach ($generated as $key => $value) {
        $both = [$key, $value];
    }
    $empty = generated(1);
    $delegated = delegated();
    foreach ($delegated as $key => $value) {
        $all = [$key, $value];
    }
    $result = $delegated->getReturn();

    return $result;
}

function stops($n)
{
    if ($n == 2) {
        $refused = refuses();
    }
    if ($n) {
        $forever = forever(0);
    }

    return $n;
}

function link1($n)
{
    return link2($n);
}

function link2($n)
{
    return link3($n);
}

function link3($n)
{
    return link4($n);
}

function link4($n)
{
    return link5($n);
}

function link5($n)
{
    return link6($n);
}

function link6($n)
{
    return link7($n);
}

function link7($n)
{
    return link8($n);
}

function link8($n)
{
    return link9($n);
}

function link9($n)
{
    return link10($n);
}

function link10($n)
{
    return link11($n);
}

function link11($n)
{
    return link12($n);
}

function link12($n)
{
    return link13($n);
}

function link13($n)
{
    return link14($n);
}

function link14($n)
{
    return link15($n);
}

function link15($n)
{
    return link16($n);
}

function link16($n)
{
    return link17($n);
}

function link17($n)
{
    return link18($n);
}

function link18($n)
{
    return link19($n);
}

function link19($n)
{
    return link20($n);
}

function link20($n)
{
    return $n > 1 ? 'x' : null;
}

function ping($n)
{
    return $n > 0 ? pong($n - 1) : 'ping';
}

function pong($n)
{
    return $n > 0 ? ping($n - 1) : 'pong';
}

function usesLinks()
{
    $link = link1(2);
    $middle = link9(1);
    $ping = ping(3);
}

function tree($n)
{
    if ($n === 0) {
        return 'leaf';
    }
    $children = [];
    foreach (range(1, $n) as $child) {
        $children["child $child"] = tree($n - 1);
    }
    return $children;
}

final class Nodes
{
    public function walk($n)
    {
        $walked = $this->node($n);
        return $walked;
    }

    private function node($n)
    {
        if ($n === 0) {
            return null;
        }
        $list = [];
        for ($i = 0; $i < $n; $i++) {
            $list[$n % 2 ? "n$i" : $i] = $this->node($n - 1);
        }
        return $n > 5 ? 'many' : $list;
    }
}

function usesTrees()
{
    $tree = tree(3);
    $walked = (new Nodes())->walk(4);
}
