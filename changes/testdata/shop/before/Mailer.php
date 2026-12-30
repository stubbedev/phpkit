<?php
namespace App;

class Mailer extends Base
{
    private int $sent = 0;

    public function send(string $to): void
    {
        $this->sent++;
        mail($to, 'subject', 'text');
        Mailer::note();
    }

    public static function note(): void
    {
        echo 'sent';
    }

    public function sent(): int
    {
        return $this->sent;
    }
}
