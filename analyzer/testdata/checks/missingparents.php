<?php

namespace Checks\MissingParents;

interface Marked {}

class Base implements Marked {}

class Child extends Base
{
    const parent|null HELD = null;

    public function both(parent&Marked $value): void {}
}

class Alone
{
    const parent|null HELD = null;

    public function both(parent&Marked $value): void {}

    public function either(null|(parent&Marked) $value): void {}
}

trait Shared
{
    public function both(parent&Marked $value): void {}
}
