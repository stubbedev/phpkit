<?php

namespace Undeclared\Groups;

function boxedAsks()
{
    $content = (new Box())->open(1)->content();
    $opened = (new Box())->opened();
    $up = (new LongWalk())->up(3);
}
