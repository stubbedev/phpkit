<?php

namespace Answering;

function shelved(Shelf $shelf, Shelf20 $last): int
{
    $shelf->label = 'label';
    $shelf->holds();
    $last->label = 'last';
    $last->holds();

    return \strlen($shelf->label) + \strlen($last->label);
}
