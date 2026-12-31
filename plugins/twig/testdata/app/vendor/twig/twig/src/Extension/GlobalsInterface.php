<?php

namespace Twig\Extension;

interface GlobalsInterface
{
    /** @return array<string, mixed> */
    public function getGlobals(): array;
}
