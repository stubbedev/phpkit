<?php
namespace App\Services;

interface Mailer
{
    public function send(string $to): bool;
}
