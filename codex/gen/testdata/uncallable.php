<?php

final class Concrete
{
    abstract public function __construct();
    public function called(): int {}
}

abstract class Base
{
    abstract public function __construct();
}

trait Shared
{
    abstract public function shared();
}
