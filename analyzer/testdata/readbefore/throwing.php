<?php

rejects(4.0);

/** @throws \LogicException */
function rejects(float $value): void
{
    throw new \LogicException((string) $value);
}
