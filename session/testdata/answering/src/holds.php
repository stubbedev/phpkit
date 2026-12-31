<?php

namespace Answering;

function filled(Base $base): int
{
    $base->fluent()->fills();

    return \strlen($base->held);
}

function touched(Base $base): int
{
    $base->held = 'held';
    (new Base())->touches($base);

    return \strlen($base->held);
}

function named(Heir $heir): int
{
    $heir->held = 'held';
    $heir->named();

    return \strlen($heir->held);
}
