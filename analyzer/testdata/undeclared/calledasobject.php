<?php

namespace Undeclared\CalledAsObject;

abstract class Base
{
    protected $label = 'base';

    final public function __construct() { }

    private function made($value) { return [$value, new static]; }
    private function named($value) { return [$value, static::class]; }
    private function self($value) { return [$value, $this]; }
    private function labelled($value) { return [$value, $this->label]; }
    public function making() { return $this->made(5); }
    public function naming() { return $this->named(5); }
    public function selfing() { return $this->self(5); }
    public function labelling() { return $this->labelled(5); }
}
final class One extends Base { }
final class Two extends Base { }

$made = (new One)->making();
$named = (new Two)->naming();
$self = (new Two)->selfing();
$labelled = (new One)->labelling();

echo get_class($made[1]), ' ', $named[1], ' ', get_class($self[1]), ' ', $labelled[1], "\n";
