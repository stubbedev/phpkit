<?php

namespace App\ArgumentWrites;

final class Flag
{
    public bool $on = true;
}

final class Fresh
{
    public function __construct(Flag $flag)
    {
        echo $flag->on ? 'on' : 'off';
    }
}

final class Spent
{
    /** @phpstan-impure */
    public function __construct(Flag $flag)
    {
        $flag->on = true;
    }
}

/** @phpstan-all-methods-impure */
final class Writers
{
    public static function check(Flag $flag): bool
    {
        return $flag->on;
    }
}

final class Holder
{
    public bool $ready = true;

    public static function poke(Flag $flag): void
    {
        $flag->on = true;
    }

    public static function peek(Flag $flag): bool
    {
        return $flag->on;
    }

    /** @phpstan-pure-unless-parameter-passed $flag */
    public static function passed(?Flag $flag = null): bool
    {
        return $flag !== null;
    }

    public static function claim(self $holder): void
    {
        $holder->ready = true;
    }

    /** @return $this */
    public function chain(Flag $flag)
    {
        echo $flag->on ? 'on' : 'off';
        return $this;
    }

    /**
     * @return $this
     * @phpstan-impure
     */
    public function chainWriting(Flag $flag)
    {
        $flag->on = true;
        return $this;
    }

    public function staticWrite(Flag $flag): void
    {
        $flag->on = false;
        self::poke($flag);
        if ($flag->on) {
            echo 'written';
        }
    }

    public function staticRead(Flag $flag): void
    {
        $flag->on = false;
        self::peek($flag);
        if ($flag->on) {
            echo 'kept';
        }
    }

    public function thisPassed(): void
    {
        $this->ready = false;
        self::claim($this);
        if ($this->ready) {
            echo 'written';
        }
    }

    public function aliasPassed(Flag $flag): void
    {
        $alias = $flag;
        $flag->on = false;
        poke($alias);
        if ($flag->on) {
            echo 'written';
        }
    }

    public function functionWrite(Flag $flag): void
    {
        $flag->on = false;
        poke($flag);
        if ($flag->on) {
            echo 'written';
        }
    }

    public function functionRead(Flag $flag): void
    {
        $flag->on = false;
        peek($flag);
        if ($flag->on) {
            echo 'kept';
        }
    }

    public function methodWrite(Flag $flag, Sink $sink): void
    {
        $flag->on = false;
        $sink->take($flag);
        if ($flag->on) {
            echo 'written';
        }
    }

    public function namedWrite(Flag $flag): void
    {
        $flag->on = false;
        poke(flag: $flag);
        if ($flag->on) {
            echo 'written';
        }
    }

    public function constructed(Flag $flag): void
    {
        $flag->on = false;
        new Fresh($flag);
        if ($flag->on) {
            echo 'kept';
        }
    }

    public function impureConstructed(Flag $flag): void
    {
        $flag->on = false;
        new Spent($flag);
        if ($flag->on) {
            echo 'written';
        }
    }

    public function impureClass(Flag $flag): void
    {
        $flag->on = false;
        Writers::check($flag);
        if ($flag->on) {
            echo 'written';
        }
    }

    public function parameterPassed(Flag $flag): void
    {
        $flag->on = false;
        self::passed($flag);
        if ($flag->on) {
            echo 'written';
        }
    }

    public function fluent(Flag $flag): void
    {
        $flag->on = false;
        $this->chain($flag);
        if ($flag->on) {
            echo 'kept';
        }
    }

    public function fluentWriting(Flag $flag): void
    {
        $flag->on = false;
        $this->chainWriting($flag);
        if ($flag->on) {
            echo 'written';
        }
    }

    public function inArray(Flag $flag): void
    {
        $flag->on = false;
        pokeAll([$flag]);
        if ($flag->on) {
            echo 'kept';
        }
    }
}

final class Sink
{
    public function take(Flag $flag): void
    {
        $flag->on = true;
    }
}

function poke(Flag $flag): void
{
    $flag->on = true;
}

function peek(Flag $flag): bool
{
    return $flag->on;
}

/** @param list<Flag> $flags */
function pokeAll(array $flags): void
{
    foreach ($flags as $flag) {
        $flag->on = true;
    }
}
