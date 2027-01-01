<?php

namespace Aliased;

trait Inner
{
    public function run(): int { return 1; }

    public function stay(): int { return 2; }
}

trait Outer
{
    use Inner {
        run as protected runInner;
        run as final runLast;
        stay as private;
    }
}

class Root
{
    use Outer { runInner as public runOuter; }

    public const C0 = 0;
    public const C1 = 1;
    public const C2 = 2;
    public const C3 = 3;
    public const C4 = 4;
    public const C5 = 5;
    public const C6 = 6;
    public const C7 = 7;
    public const C8 = 8;
    public const C9 = 9;
    public const C10 = 10;
    public const C11 = 11;
    public const C12 = 12;
    public const C13 = 13;
    public const C14 = 14;
    public const C15 = 15;
    public const C16 = 16;
    public const C17 = 17;
    public const C18 = 18;
    public const C19 = 19;
    public const C20 = 20;
    public const C21 = 21;
    public const C22 = 22;
    public const C23 = 23;
    public const C24 = 24;
    public const C25 = 25;
    public const C26 = 26;
    public const C27 = 27;
    public const C28 = 28;
    public const C29 = 29;
    public const C30 = 30;
    public const C31 = 31;
    public const C32 = 32;
    public const C33 = 33;
    public const C34 = 34;
    public const C35 = 35;
    public const C36 = 36;
    public const C37 = 37;
    public const C38 = 38;
    public const C39 = 39;
}

class Middle extends Root
{
    public function own(): int { return 3; }
}

class Leaf extends Middle
{
    use Inner { run as RUNOUTER; }
}
