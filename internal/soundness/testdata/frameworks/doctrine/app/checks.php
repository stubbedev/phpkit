<?php

namespace App;

use App\Entity\Post;
use App\Entity\User;
use Doctrine\Common\Collections\Criteria;
use Doctrine\ORM\AbstractQuery;
use Doctrine\ORM\Query;

function repositories(): void
{
    $em = Database::manager();
    $users = $em->getRepository(User::class);
    $posts = $em->getRepository(Post::class);
    $found = $users->find(1);
    $absent = $users->find(99);
    $managed = $em->find(User::class, 1);
    $all = $users->findAll();
    $some = $users->findBy(['email' => 'a@example.com'], ['createdAt' => 'DESC']);
    $one = $users->findOneBy(['nickname' => 'bee']);
    $count = $users->count(['active' => true]);
    $active = $users->active();
    $named = $users->named('bee');
    $magic = $users->findByEmail('a@example.com');
    $magicOne = $users->findOneByEmail('zzz');
    $magicCount = $users->countByEmail('a@example.com');
    $post = $posts->findOneBy(['title' => 'First']);
    $author = $post?->author;
    $reference = $em->getReference(User::class, 1);
}

function associations(): void
{
    $user = Database::manager()->getRepository(User::class)->findOneBy(['email' => 'a@example.com']);
    if ($user === null) {
        return;
    }
    $posts = $user->posts;
    $first = $user->posts->first();
    $size = $user->posts->count();
    $array = $user->posts->toArray();
    $titles = $user->posts->map(fn (Post $post): string => $post->title);
    $filtered = $user->posts->filter(fn (Post $post): bool => $post->views > 5);
    $criteria = Criteria::create()->setMaxResults(1);
    $status = $user->status;
    $settings = $user->settings;
    foreach ($user->posts as $key => $post) {
        $title = $post->title;
        $index = $key;
    }
}

function results(): void
{
    $users = Database::manager()->getRepository(User::class);
    $query = $users->createQueryBuilder('u')->where('u.active = true')->orderBy('u.email')->getQuery();
    $list = $query->getResult();
    $objects = $query->getResult(Query::HYDRATE_OBJECT);
    $arrays = $query->getResult(AbstractQuery::HYDRATE_ARRAY);
    $arrayResult = $query->getArrayResult();
    $executed = $query->execute();
    foreach ($query->toIterable() as $user) {
        $iterated = $user;
    }
    $limited = $users->createQueryBuilder('u')->setMaxResults(1)->getQuery();
    $single = $limited->getSingleResult();
    $maybe = $users->createQueryBuilder('u')->where("u.email = 'none'")->getQuery()->getOneOrNullResult();
    $joinOnly = $users->createQueryBuilder('u')->join('u.posts', 'p')->getQuery()->getResult();
}

function fields(): void
{
    $em = Database::manager();
    $users = $em->getRepository(User::class);
    $fields = $em->createQueryBuilder()->select('u.email, u.nickname AS nick')->addSelect('u.balance')->from(User::class, 'u')->getQuery()->getResult();
    $typed = $users->createQueryBuilder('u')->select('u.id', 'u.status', 'u.createdAt', 'u.active', 'u.score', 'u.settings')->getQuery()->getResult();
    $one = $users->createQueryBuilder('u')->select('u.status', 'u.createdAt')->setMaxResults(1)->getQuery()->getOneOrNullResult();
    $scalar = $users->createQueryBuilder('u')->select('u.email')->setMaxResults(1)->getQuery()->getSingleScalarResult();
    $number = $users->createQueryBuilder('u')->select('u.id')->setMaxResults(1)->getQuery()->getSingleScalarResult();
    $status = $users->createQueryBuilder('u')->select('u.status')->setMaxResults(1)->getQuery()->getSingleScalarResult();
    $created = $users->createQueryBuilder('u')->select('u.createdAt')->setMaxResults(1)->getQuery()->getSingleScalarResult();
    $enabled = $users->createQueryBuilder('u')->select('u.active')->setMaxResults(1)->getQuery()->getSingleScalarResult();
    $balance = $users->createQueryBuilder('u')->select('u.balance')->setMaxResults(1)->getQuery()->getSingleScalarResult();
    $score = $users->createQueryBuilder('u')->select('u.score')->setMaxResults(1)->getQuery()->getSingleScalarResult();
    $nullable = $users->createQueryBuilder('u')->select('u.nickname')->setMaxResults(1)->getQuery()->getSingleScalarResult();
    $count = $users->createQueryBuilder('u')->select('COUNT(u.id)')->getQuery()->getSingleScalarResult();
    $counted = $users->createQueryBuilder('u')->select('COUNT(u.id) AS total')->getQuery()->getResult();
    $column = $users->createQueryBuilder('u')->select('u.email')->getQuery()->getSingleColumnResult();
}

function dql(): void
{
    $em = Database::manager();
    $list = $em->createQuery('SELECT u FROM App\Entity\User u')->getResult();
    $joined = $em->createQuery('SELECT u, p FROM App\Entity\User u JOIN u.posts p')->getResult();
    $fields = $em->createQuery('SELECT p.title, p.views FROM App\Entity\Post p')->getResult();
    $total = $em->createQuery('SELECT COUNT(u) FROM App\Entity\User u')->getSingleScalarResult();
    $sum = $em->createQuery('SELECT SUM(p.views) FROM App\Entity\Post p')->getSingleScalarResult();
    $keyed = $em->createQuery('SELECT u FROM App\Entity\User u INDEX BY u.id')->getResult();
    $keyedByMail = $em->createQuery('SELECT u FROM App\Entity\User u INDEX BY u.email')->getResult();
    $keyedArrays = $em->createQuery('SELECT u FROM App\Entity\User u INDEX BY u.id')->getArrayResult();
    $keyedOne = $em->createQuery('SELECT u FROM App\Entity\User u INDEX BY u.id')->setMaxResults(1)->getOneOrNullResult();
    $keyedFields = $em->createQuery('SELECT u.email, u.id FROM App\Entity\User u INDEX BY u.email')->getResult();
    $keyedOther = $em->createQuery('SELECT u.id FROM App\Entity\User u INDEX BY u.email')->getResult();
    $keyedMixed = $em->createQuery('SELECT u, u.email AS mail FROM App\Entity\User u INDEX BY u.email')->getResult();
    $hidden = $em->createQuery('SELECT u, u.email AS HIDDEN mail FROM App\Entity\User u ORDER BY mail')->getResult();
    $mixed = $em->createQuery('SELECT u, COUNT(p.id) AS posts, MAX(p.views) FROM App\Entity\User u LEFT JOIN u.posts p GROUP BY u.id')->getResult();
    $mixedArrays = $em->createQuery('SELECT u AS user, u.createdAt FROM App\Entity\User u')->getArrayResult();
    $kind = $em->createQuery('SELECT v FROM App\Entity\Vehicle v WHERE v INSTANCE OF App\Entity\Lorry')->getResult();
    $kinds = $em->createQuery('SELECT v FROM App\Entity\Vehicle v WHERE v NOT INSTANCE OF (App\Entity\Lorry)')->getResult();
    $vehicles = $em->createQuery('SELECT v FROM App\Entity\Vehicle v INDEX BY v.id')->getResult();
    $member = $em->createQuery('SELECT u FROM App\Entity\User u WHERE :post MEMBER OF u.posts')->setParameter('post', 1)->getResult();
    $filled = $em->createQuery('SELECT u FROM App\Entity\User u WHERE u.posts IS NOT EMPTY')->getResult();
    $objects = $em->createQuery('SELECT NEW App\Entity\Summary(u.id, u.email) FROM App\Entity\User u')->getResult();
    $partial = $em->createQuery('SELECT PARTIAL u.{id, email} FROM App\Entity\User u')->getArrayResult();
    $linked = $em->createQuery('SELECT p.title, p.views AS seen, u.email FROM App\Entity\User u LEFT JOIN u.posts p')->getResult();
    $computed = $em->createQuery('SELECT p.id + 1 AS next, MAX(p.id), CASE WHEN p.id > 1 THEN 1 ELSE 0 END AS big, LENGTH(p.title) AS long, IDENTITY(p.author) AS author FROM App\Entity\Post p GROUP BY p.id')->getResult();
    $nested = $em->createQuery('SELECT u.id, (SELECT COUNT(q.id) FROM App\Entity\Post q) AS posts FROM App\Entity\User u')->getResult();
    $roots = $em->createQuery('SELECT u FROM App\Entity\User u, App\Entity\Post p')->getResult();
    $joinedClass = $em->createQuery('SELECT p FROM App\Entity\User u JOIN App\Entity\Post p WITH p.author = u')->getResult();
}

function connection(): void
{
    $connection = Database::manager()->getConnection();
    $row = $connection->fetchAssociative('SELECT 1 AS one');
    $value = $connection->fetchOne('SELECT 1');
    $rows = $connection->fetchAllAssociative('SELECT 1 AS one');
    $column = $connection->fetchFirstColumn('SELECT 1');
    $pairs = $connection->fetchAllKeyValue('SELECT 1, 2');
    $affected = $connection->executeStatement('UPDATE user SET active = 1');
}
