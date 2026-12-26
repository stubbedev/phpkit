<?php

namespace Readings\Classes;

final class Basket
{
    private $lines = [];
    private $total;
    private $currency = 'DKK';
    private $rounding;

    public function __construct($currency)
    {
        $this->currency = strtoupper($currency);
        $this->rounding = new Rounding();
    }

    public function add($name, $count)
    {
        $this->lines[] = $this->line($name, $count);
        $this->total = null;
        return $this;
    }

    private function line($name, $count)
    {
        return ['name' => $name, 'price' => $this->priced($count), 'at' => count($this->lines)];
    }

    private function priced($count)
    {
        return $this->rounded(2.5) * 3;
    }

    private function rounded($amount)
    {
        return $this->rounding->round($amount);
    }

    public function total()
    {
        if ($this->total === null) {
            $this->total = $this->summed();
        }
        return $this->total;
    }

    private function summed()
    {
        $sum = 0;
        foreach ($this->lines as $line) {
            $sum += $line['price'];
        }
        return $sum;
    }

    public function describe()
    {
        return $this->label() . ': ' . $this->total() . ' ' . $this->currency();
    }

    public function label()
    {
        return $this->isEmpty() ? 'nothing' : $this->counted();
    }

    public function isEmpty()
    {
        return $this->lines === [];
    }

    private function counted()
    {
        return count($this->lines) . ' lines';
    }

    public function currency()
    {
        return $this->currency;
    }
}

final class Rounding
{
    private $steps = 0;

    public function round($amount)
    {
        $this->steps = $this->step();
        return (int) round($amount);
    }

    private function step()
    {
        return $this->steps + 1;
    }

    public function steps()
    {
        return $this->steps;
    }
}

final class Tree
{
    private $built = [];

    public function build($depth)
    {
        $this->built = $this->node($depth);
        return $this->built;
    }

    private function node($depth)
    {
        if ($depth === 0) {
            return null;
        }
        return ['left' => $this->node($depth - 1), 'right' => $this->leaf($depth)];
    }

    private function leaf($depth)
    {
        return $depth > 1 ? $this->node($depth - 1) : 'leaf';
    }
}

function usesClasses()
{
    $basket = (new Basket('dkk'))->add('tea', 2)->add('milk', 1);
    $total = $basket->total();
    $described = $basket->describe();
    $tree = (new Tree())->build(3);
    return [$total, $described, $tree, (new Rounding())->steps()];
}
