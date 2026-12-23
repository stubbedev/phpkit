<?php

namespace App;

final class Mailer
{
    public function send(string $to): bool
    {
        return $to !== '';
    }
}

final class Clock
{
    public function hour(): int
    {
        return 12;
    }
}

final class Report
{
    public function __construct(public string $title = '', public int $pages = 0)
    {
    }
}
