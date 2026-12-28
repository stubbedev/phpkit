<?php

namespace Undeclared\Groups;

function oddAsks()
{
    $odd = isOdd(3);
    $paid = (new Buyer())->pay(1);
}
