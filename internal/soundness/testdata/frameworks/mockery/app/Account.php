<?php

namespace App;

class Account
{
    public function __construct(private string $email = 'a@example.com')
    {
    }

    public function email(): string
    {
        return $this->email;
    }

    public function notify(Mailer $mailer): bool
    {
        return $mailer->send($this->email());
    }
}
