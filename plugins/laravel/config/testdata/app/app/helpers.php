<?php

function tune(string $key, mixed $value): void
{
    config([$key => $value]);
}
