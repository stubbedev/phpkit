<?php

namespace Undeclared\Groups;

function nestingAsks()
{
    $outer = outer(3);
    $counts = counts(3);
    $down = (new LongWalk())->down(4);
}
