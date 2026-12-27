<?php

namespace Undeclared\TakenArguments;

final class Taker
{
    public function whole(int $whole, ...$rest) {}

    public static function text(string $text) {}

    public function answer()
    {
        return 1;
    }
}

class OpenTaker
{
    public function whole(int $whole) {}

    final public function closed(int $whole) {}
}

final class AnyTaker
{
    public function whole($any) {}
}

function takesWhole(int $whole, $other = null) {}

function takesBool(bool $flag) {}

function takesRows(array $rows) {}

function takesDefault(int $whole = null) {}

function takesObject(object $object) {}

function takesTaker(Taker $taker) {}

function takesOpen(OpenTaker $taker) {}

/** @param int $whole */
function takesDocumented($whole) {}

function replaces(&$value)
{
    $value = [];

    return 1;
}

function shown($value)
{
    takesWhole($value);
    $whole = $value;

    return $whole;
}

function kinds($text, $flag, $rows, $either, $taker, $builtin)
{
    Taker::text($text);
    $shownText = $text;
    takesBool($flag);
    $shownFlag = $flag;
    takesRows($rows);
    $shownRows = $rows;
    takesDefault($either);
    $shownEither = $either;
    takesTaker($taker);
    $shownTaker = $taker;
    trim($builtin);
    $shownBuiltin = $builtin;
}

function leftUnknown($object, $open, $documented, $overridable)
{
    takesObject($object);
    $shownObject = $object;
    takesOpen($open);
    $shownOpen = $open;
    takesDocumented($documented);
    $shownDocumented = $documented;
    (new OpenTaker())->whole($overridable);
    $exact = $overridable;
}

function methods(Taker $taker, OpenTaker $open, Taker|AnyTaker $either, $one, $two, $three, $four)
{
    $taker->whole($one);
    $final = $one;
    $open->whole($two);
    $overridable = $two;
    $open->closed($three);
    $closed = $three;
    $either->whole($four);
    $other = $four;
}

function skipped(?Taker $taker, $value)
{
    $taker?->whole($value);
    $kept = $value;
}

/** @param list<int> $spread */
function byPosition($first, $second, array $spread, $rest)
{
    takesWhole(other: $first, whole: $second);
    $any = $first;
    $whole = $second;
    (new Taker())->whole(1, $rest, ...$spread);
    $variadic = $rest;
}

function writtenLater($assigned, $stepped, $referred)
{
    takesWhole($assigned, $assigned = 'text');
    $text = $assigned;
    takesWhole($stepped, $stepped .= 'text');
    $joined = $stepped;
    takesWhole($referred, replaces($referred));
    $list = $referred;
}

function caught($value)
{
    try {
        takesRows($value);
        $taken = $value;
    } catch (\TypeError) {
        $refused = $value;
    } finally {
        $either = $value;
    }
}

function keptNonNull($value)
{
    if ($value === null) {
        return;
    }
    trim($value);
    $text = $value;
}

/** @param array<string>|int|null $value */
function known($value)
{
    takesWhole($value);
    $whole = $value;
}

/**
 * @param string|array|null $value
 * @param Taker|array|string $either
 */
function knownText($value, $either)
{
    Taker::text($value);
    $text = $value;
    Taker::text($either);
    $kept = $either;
}

function calledOn(Taker|string|null $taker)
{
    $taker->answer();
    $called = $taker;
}

function ofGlobal()
{
    global $shared;
    trim($shared);
    changesGlobal();
    $changed = $shared;
}

function changesGlobal()
{
    global $shared;
    $shared = [];
}

function referred(&$given, $assigned, $itemized, $captured, $rows)
{
    static $kept;
    trim($kept);
    $shownKept = $kept;
    trim($given);
    $shownGiven = $given;
    $alias = &$assigned;
    trim($assigned);
    $alias = [];
    $shownAssigned = $assigned;
    $list = [&$itemized];
    trim($itemized);
    $list[0] = [];
    $shownItemized = $itemized;
    $change = function () use (&$captured) {
        $captured = [];
    };
    trim($captured);
    $change();
    $shownCaptured = $captured;
    foreach ($rows as &$row) {
        trim($row);
        $rows[0] = [];
        $shownRow = $row;
    }
}

final class Holder
{
    private $held;

    public function hold(&$held)
    {
        $this->held = &$held;
    }

    public function change()
    {
        $this->held = [];
    }
}

function heldByCallee(Holder $holder, $value)
{
    $holder->hold($value);
    trim($value);
    $holder->change();
    $changed = $value;
}

function inLoop($value)
{
    for ($i = 0; $i < 2; $i++) {
        trim($value);
        $text = $value;
        $value = $i ? 'text' : 1.5;
    }
}

$shared = 'text';
shown('5');
shown(1.5);
kinds(5, 'text', [1], null, new Taker(), null);
kinds(new \Exception(), 0, [], '5', new Taker(), true);
kinds(gmp_init(5), 0, [], '5', new Taker(), new \tidy());
kinds(new \Ds\Vector(), 0, [], '5', new Taker(), new \Ds\Pair(1, 2));
leftUnknown(new Taker(), new OpenTaker(), 'text', '5');
methods(new Taker(), new OpenTaker(), new AnyTaker(), 1, '2', 3.0, 'text');
skipped(null, 'text');
skipped(new Taker(), 1);
byPosition('text', '5', [1], 'rest');
writtenLater(1, 2, 3);
caught('text');
caught([1]);
keptNonNull(null);
keptNonNull(1.5);
known(5);
knownText('text', 'text');
calledOn(new Taker());
ofGlobal();
$given = 'text';
referred($given, 'text', 'text', 'text', ['text']);
heldByCallee(new Holder(), 'text');
inLoop(true);
