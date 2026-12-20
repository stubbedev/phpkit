<?php

namespace App;

use Assert\Assert;

final class BeberleiChains
{
    public function chains(mixed $a, ?int $b, mixed $c, mixed $d, mixed $e, mixed $f, mixed $g, Thing|int $h): void
    {
        Assert::that($a)->string();
        $string = $a;
        Assert::that($b)->notNull();
        $notNull = $b;
        Assert::that($c)->notNull()->integer();
        $lastLink = $c;
        Assert::that($d)->isInstanceOf(Widget::class);
        $instance = $d;
        \Assert\that($e)->string();
        $function = $e;
        Assert::that($f, 'message', 'path')->integer('message');
        $withArguments = $f;
        Assert::that($g)->string()->notEmpty();
        $notLastLink = $g;
        Assert::that($h)->notIsInstanceOf(Thing::class);
        $notInstance = $h;
    }

    public function modifiers(mixed $a, mixed $b, mixed $c, mixed $d, mixed $e, mixed $f, mixed $g): void
    {
        Assert::thatNullOr($a)->string();
        $thatNullOr = $a;
        Assert::that($b)->nullOr()->string();
        $nullOr = $b;
        Assert::thatAll($c)->integer();
        $thatAll = $c;
        Assert::that($d)->all()->integer();
        $all = $d;
        Assert::thatAllNullOr($e)->string();
        $thatAllNullOr = $e;
        Assert::that($f)->all()->nullOr()->string();
        $allNullOr = $f;
        Assert::that($g)->nullOr()->notNull();
        $nullOrNotNull = $g;
    }

    public function lazy(mixed $a, mixed $b, mixed $c, mixed $d, mixed $e): void
    {
        Assert::lazy()
            ->that($a, 'a')->string()
            ->that($b, 'b')->nullOr()->integer()
            ->that($c, 'c')->tryAll()->notNull()->isInstanceOf(Widget::class)
            ->that($d, 'd')->all()->string()
            ->verifyNow();
        $lazyString = $a;
        $lazyNullOr = $b;
        $lazyInstance = $c;
        $lazyAll = $d;
        Assert::lazy()->that($e, 'e')->string();
        $unverified = $e;
    }
}
