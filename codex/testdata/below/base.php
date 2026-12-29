<?php

namespace Below;

class Base
{
}

class Other
{
}

class_alias(Base::class, 'Below\Alias');

class Child extends Alias
{
}

class Grand extends CHILD implements \Countable
{
    use Counted;
}

class LoopA extends LoopB
{
}

class LoopB extends LoopA
{
}

class Orphan extends Missing
{
}
