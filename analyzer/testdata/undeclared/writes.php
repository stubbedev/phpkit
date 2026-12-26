<?php

namespace Undeclared\Writes;

class Fluent
{
    final public function chain()
    {
        return $this;
    }

    final public static function make()
    {
        return new static();
    }

    final public function other()
    {
        return static::class;
    }

    final public function hook()
    {
        return $this->hooked();
    }

    public function hooked()
    {
        return 1;
    }

    public static function named()
    {
        return static::hookedToo();
    }

    public static function hookedToo()
    {
        return 1;
    }
}

final class FluentChild extends Fluent
{
    public function hooked()
    {
        return 'child';
    }

    public static function hookedToo()
    {
        return 'child';
    }

    public function run()
    {
        $chain = $this->chain();
        $made = self::make();
        $made = parent::make();
        $class = $this->other();
        $hook = $this->hook();
        $named = parent::named();
        $named = Fluent::named();
    }
}

final class Compound
{
    private $divided = 4;
    private $power = 2;
    private $joined = 1;
    private $coalesced;
    private $bits = 1;
    private $list = [];
    private $counts = [];
    private $sum = [];
    private $union = ['a' => 1];
    private $looped;
    private $key;
    private $swapA = 1;
    private $swapB = 'b';
    private $text = 'abc';
    private $caught;
    private $tested = false;

    public function write(string $word)
    {
        $this->divided /= 8;
        $this->power **= -1;
        $this->joined .= $word;
        $this->coalesced ??= $word;
        $this->bits <<= 2;
        $this->list[] = $word;
        $this->list['deep']['er'][] = 1;
        $this->counts[$word]++;
        $this->sum[$word] ??= 0;
        $this->sum[$word] += 1.5;
        $this->union += ['b' => 'x'];
        foreach ([1, 'x'] as $this->key => $this->looped) {
        }
        [$this->swapA, $this->swapB] = [$this->swapB, $this->swapA];
        $this->text[1] = 'x';
        try {
            throw new \LogicException();
        } catch (\LogicException $e) {
            $this->caught = $e;
        }
        if ($this->tested = strpos($word, 'a')) {
            $this->tested = null;
        }
    }

    public function read()
    {
        $divided = $this->divided;
        $power = $this->power;
        $joined = $this->joined;
        $coalesced = $this->coalesced;
        $bits = $this->bits;
        $list = $this->list;
        $counts = $this->counts;
        $sum = $this->sum;
        $union = $this->union;
        $looped = $this->looped;
        $key = $this->key;
        $swapA = $this->swapA;
        $swapB = $this->swapB;
        $text = $this->text;
        $caught = $this->caught;
        $tested = $this->tested;
    }
}

final class BuiltinWrites
{
    private $values = ['b' => 1, 'a' => 'x'];
    private $walked = [1, 2];
    private $matches = [];
    private $scanned;
    private $parsed;
    private $count = 0;
    private $first = [3, 1];
    private $second = ['a', 'b'];
    private $percent;

    public function write()
    {
        usort($this->values, fn($a, $b) => strcmp((string) $a, (string) $b));
        array_walk($this->walked, function (&$value, $key) {
            $value = "$key";
        });
        preg_match_all('/(a)(b)?/', 'abab', $this->matches, PREG_SET_ORDER);
        sscanf('12 ab', '%d %s', $this->scanned, $this->parsed);
        str_replace('a', 'b', 'aaa', $this->count);
        array_multisort($this->first, $this->second);
        similar_text('ab', 'abc', $this->percent);
        parse_str('a=1&b[]=2', $this->parsed);
    }

    public function read()
    {
        $values = $this->values;
        $walked = $this->walked;
        $matches = $this->matches;
        $scanned = $this->scanned;
        $parsed = $this->parsed;
        $count = $this->count;
        $first = $this->first;
        $second = $this->second;
        $percent = $this->percent;
    }
}

abstract class Family
{
    private $name = 1;
    private $other = 1;

    public function rename(Family $sibling)
    {
        $sibling->name = 'x';
        $closure = static function (Family $of) {
            $of->other = 'x';
        };
        $closure($sibling);
        $name = $this->name;
        $other = $this->other;
    }

    public static function of($object)
    {
        $object->other = 2.5;
    }
}

final class Member extends Family
{
}

final class Defaults
{
    public function run()
    {
        $this->defaulted();
        $this->constant();
        $this->constant(1);
        $this->skipped(last: 1);
        $this->skipped('a');
        self::nullable(null);
        self::nullable(1);
    }

    private function defaulted($value = PHP_VERSION)
    {
        $value = $value;
        $arguments = func_get_args();
    }

    private function constant($value = self::NAMES)
    {
        $value = $value;
    }

    private function skipped($first = null, $second = [], $last = 'z')
    {
        $first = $first;
        $second = $second;
        $last = $last;
    }

    private static function nullable($value)
    {
        $value = $value;
        $value ??= 'x';
        $value = $value;
    }

    private const NAMES = ['a' => 1];
}

function finds($items, $wanted)
{
    foreach ($items as $key => $item) {
        if ($item === $wanted) {
            return $key;
        }
    }
    return false;
}

function negates($value)
{
    $negated = -$value;
    $flipped = ~7;
    $inverted = !$value;
    $times = $value * 2;
    $rest = 7 % 3;
    $shifted = 1 << 3;
    $text = "a$value";
    $compared = $value <=> 1;
    return $negated;
}

function switches($value)
{
    if (is_object($value)) {
        return 'x';
    }
    switch ($value) {
        case 1:
            $made = 1;
            break;
        case 2:
            $made = 'x';
        default:
            $made = $made ?? 2.5;
    }
    return $made;
}

function gotoes($n)
{
    $made = 1;
    again:
    if ($n-- > 0) {
        $made = $made === 1 ? 'x' : [$made];
        goto again;
    }
    return $made;
}

function extracts()
{
    $made = 1;
    extract(['made' => 'x']);
    return $made;
}

function named()
{
    $made = 1;
    $name = 'made';
    $$name = 'x';
    return $made;
}

function globals()
{
    global $undeclaredGlobal;
    $undeclaredGlobal = 1;
    setsGlobal();
    return $undeclaredGlobal;
}

function setsGlobal()
{
    $GLOBALS['undeclaredGlobal'] = 'x';
}

function captures()
{
    $made = 1;
    $set = function () use (&$made) {
        $made = 'x';
    };
    $set();
    return $made;
}

function nullsafe($object)
{
    $made = $object?->count();
    return $made;
}

function matches($value)
{
    return match (true) {
        is_int($value) => 'int',
        is_string($value) => 1,
        default => null,
    };
}

function givesFinds()
{
    $key = finds(['a' => 1, '5' => 2], 2);
    $key = finds(['a' => 1], 1);
    $key = finds([], 1);
}

function givesNegates()
{
    $negated = negates(1);
    $negated = negates(1.5);
    $negated = negates('3');
}

function givesSwitches()
{
    $made = switches(1);
    $made = switches(2);
    $made = switches(3);
}

function givesGotoes()
{
    $made = gotoes(0);
    $made = gotoes(1);
    $made = gotoes(3);
}

function givesExtracts()
{
    $made = extracts();
    $made = named();
    $made = globals();
    $made = captures();
}

function givesNullsafe()
{
    $made = nullsafe(null);
    $made = nullsafe(new \ArrayObject([1]));
}

function givesMatches()
{
    $made = matches(1);
    $made = matches('a');
    $made = matches([]);
}

function usesFluent()
{
    (new FluentChild())->run();
    $chain = (new FluentChild())->chain();
    $made = FluentChild::make();
}

function usesCompound()
{
    $compound = new Compound();
    $compound->read();
    $compound->write('banana');
    $compound->read();
    $compound->write('5');
    $compound->read();
}

function usesBuiltinWrites()
{
    $writes = new BuiltinWrites();
    $writes->read();
    $writes->write();
    $writes->read();
}

function usesFamily()
{
    $member = new Member();
    $member->rename($member);
    $member->rename(new Member());
    Family::of($member);
    $member->rename(new Member());
}

function usesDefaults()
{
    (new Defaults())->run();
}
