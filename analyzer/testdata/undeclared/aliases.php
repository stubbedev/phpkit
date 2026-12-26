<?php

namespace Undeclared\Aliases;

final class Referred
{
    private $items = [1];
    private $given = [1];
    private $looped = [1];
    private $offset = [1];
    private $nested = [[1]];
    private $destructured = [1];

    public function keep()
    {
        $one = 1;
        $items = [&$one];
        $this->items = $items;
        $one = 'x';

        $two = 1;
        $this->given = [&$two];
        $two = 'x';

        $looped = [1, 2];
        foreach ($looped as &$last) {
            $last = 3;
        }
        $this->looped = $looped;
        $last = 'x';

        $three = 1;
        $offset = [];
        $offset['a'] = &$three;
        $this->offset = $offset;
        $three = 'x';

        $four = 1;
        $inner = ['in' => &$four];
        $this->nested = ['out' => $inner];
        $four = 'x';

        $five = [1];
        $this->destructured = $five;
        [&$part] = $five;
        $this->destructured = $five;
        $part = 'x';
    }

    public function read()
    {
        $items = $this->items;
        $given = $this->given;
        $looped = $this->looped;
        $offset = $this->offset;
        $nested = $this->nested;
        $destructured = $this->destructured;
    }
}

final class Handed
{
    private $handed = [1];

    public function hand()
    {
        $value = 1;
        $this->take([&$value]);
        $value = 'x';
        $value = $value;
    }

    private function take($items)
    {
        $items = $items;
        $this->handed = $items;
    }

    public function read()
    {
        $handed = $this->handed;
    }
}

function gives()
{
    $one = 1;
    $items = [&$one];
    $copy = $items;
    $one = 'x';
    return $copy;
}

function givesGives()
{
    $gives = gives();
}

class Swept
{
    private $swept = 1;

    public function sweep($other)
    {
        foreach ($other as &$value) {
            $value = 'x';
        }
    }

    public function sweepOwn(Swept $other)
    {
        foreach ($other as &$value) {
            $value = 'x';
        }
    }

    public function read()
    {
        $swept = $this->swept;
    }
}

class SweptOwn
{
    private $swept = 1;

    public function sweep(SweptOwn $other)
    {
        foreach ($other as &$value) {
            $value = 'x';
        }
    }

    public function read()
    {
        $swept = $this->swept;
    }
}

class SweptAlias
{
    private $swept = 1;

    public function sweep()
    {
        $self = $this;
        foreach ($self as &$value) {
            $value = 'x';
        }
        array_walk($self, function (&$value) {
            $value = 2.5;
        });
    }

    public function read()
    {
        $swept = $this->swept;
    }
}

final class Callbacks
{
    public function run(string $event)
    {
        $this->handle(1);
        $this->mapped(1);
        $this->joined(1);
        $this->made(1);
        call_user_func([$this, 'han' . 'dle'], 'x');
        $names = ['map', 'ped'];
        array_map([$this, implode('', $names)], ['x']);
        $method = strtolower('JOINED');
        call_user_func([$this, $method], 'x');
        $made = array($this, $event);
        $made('x');
    }

    private function handle($value)
    {
        $value = $value;
    }

    private function mapped($value)
    {
        $value = $value;
    }

    private function joined($value)
    {
        $value = $value;
    }

    private function made($value)
    {
        $value = $value;
    }
}

final class FromOutside
{
    public function run($callback)
    {
        $this->secret(1);
        $callback('x');
    }

    private function secret($value)
    {
        $value = $value;
    }
}

final class FromOutsideString
{
    public static function run($callback)
    {
        self::secret(1);
        call_user_func($callback, 'x');
    }

    private static function secret($value)
    {
        $value = $value;
    }
}

final class Lends
{
    public function lend()
    {
        return function () {
            $this->borrowed = 'x';
            return $this->borrowed;
        };
    }

    private $borrowed = 1;
}

final class Borrower
{
    private $borrowed = 1;

    public function run($closure)
    {
        $closure->call($this);
        $borrowed = $this->borrowed;
    }
}

function addsUp($one, $two)
{
    $sum = $one + $two;
    return $sum;
}

function givesAddsUp()
{
    $sum = addsUp([1], [2, 3]);
    $sum = addsUp(1, 2.5);
}

function counts()
{
    static $n = 0;
    $n++;
    if ($n > 2) {
        $n = 'x';
        return 'done';
    }
    return $n;
}

function givesCounts()
{
    $a = counts();
    $a = counts();
    $a = counts();
}

function usesReferred()
{
    $referred = new Referred();
    $referred->keep();
    $referred->read();
}

function usesHanded()
{
    $handed = new Handed();
    $handed->hand();
    $handed->read();
}

function usesSwept()
{
    $swept = new Swept();
    $swept->sweep($swept);
    $swept->read();
    $own = new SweptOwn();
    $own->sweep($own);
    $own->read();
    $alias = new SweptAlias();
    $alias->sweep();
    $alias->read();
}

function usesCallbacks()
{
    (new Callbacks())->run('made');
}

function usesFromOutside()
{
    $from = new FromOutside();
    $from->run([$from, 'secret']);
    FromOutsideString::run([FromOutsideString::class, 'secret']);
    FromOutsideString::run('Undeclared\Aliases\FromOutsideString::secret');
}

function usesBorrower()
{
    (new Borrower())->run((new Lends())->lend());
}
