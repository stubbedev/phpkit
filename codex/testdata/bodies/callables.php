<?php

class Calls
{
    private $own;

    public function own()
    {
        $this->each([$this, 'own'], [$this, 'inherited'], ['Other', 'named'], 'Other::spelled', 'Calls::OWN');

        return function ($other) {
            $this->own = 1;
            $this->lacking = 1;
            $other->foreign();
            self::own();
        };
    }

    public function nested()
    {
        $inner = new class {
            private $inner;

            public function change()
            {
                return fn() => [$this->inner = 1, $this->own = 2];
            }
        };

        return fn() => [$this->own = 1, $this->inner = 2];
    }
}

class Passes
{
    public function pass()
    {
        return new class(new class { private $within; }) {
            private $around;

            public function change()
            {
                return fn() => [$this->around = 1, $this->within = 2];
            }
        };
    }
}

$pair = ['a', $b];
$callable = ['Calls', 'outside'];
$currencies = [['USD', 'US$'], ['US$', 'dollar'], ['1st', 'first'], 'Calls::not a name', 'Calls::'];
