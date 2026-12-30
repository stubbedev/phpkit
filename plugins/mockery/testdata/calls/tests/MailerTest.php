<?php

namespace App;

use Mockery;
use Mockery\MockInterface;

final class MailerTest
{
    public function testMocks(): void
    {
        $mailer = Mockery::mock(Mailer::class);
        $mailer->shouldReceive('send->wasSent');
        Mockery::spy(Mailer::class)->shouldHaveReceived('queue');
        Mockery::mock(Mailer::class, ['close' => null]);
        $mailer->expects()->open();
        Mockery::mock(Mailer::class, function (MockInterface $mock) {
            $mock->allows(['reset' => true]);
        });
    }
}
