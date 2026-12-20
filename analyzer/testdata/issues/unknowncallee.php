<?php

namespace App\UnknownCallee;

final class Plain
{
}

function construct(): Plain
{
    return new Plain($undefined);
}

function method(Plain $plain): void
{
    $plain->missing($absent);
}
