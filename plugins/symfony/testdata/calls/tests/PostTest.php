<?php

namespace App\Tests;

use Symfony\Bundle\FrameworkBundle\Test\WebTestCase;

final class PostTest extends WebTestCase
{
    public function testShow(int $id): void
    {
        $client = static::createClient();
        $client->request('GET', '/posts/' . $id);
        $client->request('GET', '/status/json?full=1');
        $client->request('POST', '/posts/7/pay');
        $client->request('GET', '/archive/1999');
        $client->request('POST', '/archive/old');
    }
}
