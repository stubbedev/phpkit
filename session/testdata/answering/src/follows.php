<?php

namespace Answering;

function follows(): string
{
    $base = new Base();

    return \strtoupper($base->gives());
}

function heirs(): string
{
    $heir = new Heir();

    return \strtoupper($heir->gives());
}
