<?php
namespace App\Services;

class SmtpMailer implements Mailer
{
    public function send(string $to): bool
    {
        return true;
    }

    public function host(): string
    {
        return '';
    }
}
