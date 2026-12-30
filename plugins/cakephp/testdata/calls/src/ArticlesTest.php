<?php

namespace App;

use Cake\TestSuite\IntegrationTestTrait;

final class ArticlesTest
{
    use IntegrationTestTrait;

    public function testAll(): void
    {
        $this->get('/articles/view-all/1');
    }
}
