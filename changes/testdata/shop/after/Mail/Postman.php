<?php
namespace App\Mail;

use App\Base;

class Postman extends Base
{
    private int $sent = 0;

    public function send(string $to): void
    {
        $this->sent++;
        mail($to, 'subject', 'text');
        Postman::note();
    }

    public static function note(): void
    {
        echo 'sent it';
    }

    public function sent(): int
    {
        return $this->sent;
    }
}
