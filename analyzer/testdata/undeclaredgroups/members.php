<?php

namespace Undeclared\Groups;

final class Box
{
    private $content;
    private $opened = 0;

    public function open($n)
    {
        $this->content = $n > 0 ? builds(0) : new Lid();
        $this->opened++;

        return $this;
    }

    public function content()
    {
        return $this->content;
    }

    public function opened()
    {
        return $this->opened;
    }
}

final class Lid
{
    public function open($n)
    {
        return new Box();
    }
}

final class Buyer
{
    private $paid = null;
    private $seller;

    public function pay($n)
    {
        $price = (new Seller())->price($n);
        $this->paid = $price;
        $this->keep($price);

        return $this->paid;
    }

    public function kept()
    {
        $this->pay(2);

        return $this->seller;
    }

    private function keep($price)
    {
        $this->seller = [$price];
    }
}

final class Seller
{
    private $asked;

    public function price($n)
    {
        if ($n > 0) {
            $this->asked = (new Buyer())->pay($n - 1);
        }

        return $n > 0 ? $this->asked : 'free';
    }

    public function asked()
    {
        $this->price(1);

        return $this->asked;
    }
}

abstract class Walk
{
    public function down($n)
    {
        return $n > 0 ? $this->up($n - 1) : $this->end();
    }

    public function up($n)
    {
        return $n > 0 ? $this->down($n - 1) : 1;
    }

    abstract protected function end();
}

final class LongWalk extends Walk
{
    protected function end()
    {
        return 'end';
    }
}

final class Filled
{
    private $value;
    private $given;

    public function fill($n)
    {
        $this->given = $n > 0 ? (new Filler())->fill($n - 1) : $n;
        $this->value = $this->given === null ? 'nothing' : $this->given;

        return $this->value;
    }
}

final class Filler
{
    public function fill($n)
    {
        return $n > 0 ? (new Filled())->fill($n - 1) : 1;
    }
}
