<?php

namespace App;

use App\Entity\Lorry;
use App\Entity\Post;
use App\Entity\User;
use App\Entity\Vehicle;
use Doctrine\DBAL\DriverManager;
use Doctrine\ORM\EntityManager;
use Doctrine\ORM\ORMSetup;
use Doctrine\ORM\Tools\SchemaTool;

final class Database
{
    private static ?EntityManager $manager = null;

    public static function manager(): EntityManager
    {
        return self::$manager ??= self::open();
    }

    private static function open(): EntityManager
    {
        $config = ORMSetup::createAttributeMetadataConfig([__DIR__], true);
        $config->enableNativeLazyObjects(true);
        $manager = new EntityManager(DriverManager::getConnection(['driver' => 'pdo_sqlite', 'memory' => true], $config), $config);
        (new SchemaTool($manager))->createSchema(array_map($manager->getClassMetadata(...), [User::class, Post::class, Vehicle::class, Lorry::class]));
        $user = new User('a@example.com');
        $user->posts->add(new Post('First', $user));
        $user->posts->add(new Post('Second', $user));
        $manager->persist(new Lorry());
        $manager->persist(new Vehicle());
        $manager->persist($user);
        $other = new User('b@example.com');
        $other->nickname = 'bee';
        $manager->persist($other);
        $manager->flush();
        $manager->clear();

        return $manager;
    }
}
