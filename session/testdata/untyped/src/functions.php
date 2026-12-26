<?php

namespace Shop;

function rounded($sum)
{
    return priced($sum)->amount();
}

function priced($sum)
{
    return new Price($sum > 0 ? 1 : 2);
}

function doubled()
{
    return rate() * 2;
}
