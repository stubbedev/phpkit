<?php

namespace IntersectionMembers;

interface Left
{
    public function left(): int;
}

interface Right
{
    public function right(): int;
}

final class Caller
{
    public function call(Left&Right $both, (Left&Right)|null $maybe): void
    {
        $both->missing();
        $both->left();
        echo $both->absent;
        $both->absent = 1;
        $maybe?->missing();
        $maybe?->right();
        $maybe->missing();
    }
}
