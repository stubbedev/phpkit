<?php

namespace AbstractProperties;

interface Sized
{
    public int $size { get; }
    public string $label { get; set; }
}

abstract class Shape
{
    abstract public int $sides { get; }
    abstract public string $name { get => 'shape'; set; }
}

class Empties implements Sized {}

class ReadsOnly implements Sized
{
    public int $size { get => 1; }
    public string $label { get => 'a'; }
}

class Fulfils implements Sized
{
    public string $label = 'a';

    public function __construct(public readonly int $size) {}
}

class Unnamed extends Shape
{
    public int $sides = 3;
}

class Named extends Shape
{
    public int $sides = 3;
    public string $name { set { } }
}

class Plain
{
    public int $size = 1;
    public string $label = 'a';
}

class Inherits extends Plain implements Sized {}

abstract class Later implements Sized {}

class Now extends Later
{
    public int $size { set { } }
    public string $label = 'a';
}

trait Measured
{
    abstract public int $width { get; }
}

class Unmeasured
{
    use Measured;
}

enum Colour implements Sized
{
    case Red;
}

$anonymous = new class implements Sized {
    public string $label = 'a';
};
