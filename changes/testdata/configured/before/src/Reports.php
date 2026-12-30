<?php

namespace App;

final class Reports
{
    public static function create(): self
    {
        return new self();
    }

    public function warmUp(): void
    {
    }

    public function onPaid(): void
    {
    }

    public static function install(): void
    {
    }

    public static function update(): void
    {
    }
}
