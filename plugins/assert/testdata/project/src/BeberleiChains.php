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

    public function held(mixed $a, mixed $b, mixed $c, mixed $d, mixed $e, mixed $f, mixed $g, mixed $h, bool $flag): void
    {
        $that = Assert::that($a);
        $that->string();
        $heldString = $a;
        $chain = Assert::that($b)->nullOr();
        $chain->integer();
        $heldNullOr = $b;
        $copied = Assert::thatAll($c);
        $copy = $copied;
        $copy->string();
        $heldCopy = $c;
        $reassigned = Assert::that($d);
        $reassigned = Assert::that($e);
        $reassigned->string();
        $replaced = $d;
        $replacing = $e;
        if ($flag) {
            $branched = Assert::that($f);
        } else {
            $branched = Assert::that($g);
        }
        $branched->string();
        $branchedOne = $f;
        $branchedOther = $g;
        $same = Assert::that($h);
        if ($flag) {
            $same->integer();
            $insideBranch = $h;
        }
        $sameBranch = $h;
    }

    public function reassigned(mixed $a, mixed $b): void
    {
        $that = Assert::that($a);
        $that = $that->nullOr();
        $that->string();
        $selfReferring = $a;
        $first = Assert::that($b);
        $second = $first->nullOr();
        $first = $second->nullOr();
        $first->integer();
        $mutual = $b;
    }

    public function subclass(mixed $a, mixed $b): void
    {
        StrictAssert::that($a)->string();
        $subclassStart = $a;
        $that = StrictAssert::thatNullOr($b);
        $that->integer();
        $subclassHeld = $b;
    }
}
