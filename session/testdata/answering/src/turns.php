<?php

namespace Answering;

function turns(Basket $basket): int
{
    $basket->note = 'note';
    $basket->repeats(2);

    return \strlen($basket->note);
}
