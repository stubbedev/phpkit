<?php

namespace App;

interface Mailer
{
    public function send(string $to): bool;

    public function sent(): int;
}
