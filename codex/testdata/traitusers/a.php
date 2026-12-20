<?php

namespace Users;

trait Inner
{
}

trait Outer
{
    use Inner;
}

final class First
{
    use Outer;
}
