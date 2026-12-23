<?php
namespace App\Service;

use App\Entity\Post;
use App\Entity\User;
use App\Repository\UserRepository;
use Doctrine\ORM\AbstractQuery;
use Doctrine\ORM\EntityManagerInterface;
use Doctrine\ORM\Query;
use Doctrine\ORM\QueryBuilder;

function queries(EntityManagerInterface $em, UserRepository $users, QueryBuilder $given): void
{
    $qb = $users->createQueryBuilder('u');
    $filtered = $users->createQueryBuilder('u')->where('u.active = true')->andWhere('u.email LIKE :e')->setParameter('e', 'x')->orderBy('u.email');
    $list = $filtered->getQuery()->getResult();
    $object = $filtered->getQuery()->getResult(Query::HYDRATE_OBJECT);
    $arrays = $filtered->getQuery()->getResult(AbstractQuery::HYDRATE_ARRAY);
    $arrayResult = $filtered->getQuery()->getArrayResult();
    $maybe = $filtered->getQuery()->getOneOrNullResult();
    $single = $filtered->getQuery()->getSingleResult();
    $iterated = $filtered->getQuery()->toIterable();
    $executed = $filtered->getQuery()->execute();
    $fromEm = $em->createQueryBuilder()->select('p')->from(Post::class, 'p')->getQuery()->getResult();
    $fromFirst = $em->createQueryBuilder()->from(Post::class, 'p')->select('p')->getQuery()->getOneOrNullResult();
    $fields = $em->createQueryBuilder()->select('u.email, u.nickname AS nick')->addSelect('u.balance')->from(User::class, 'u')->getQuery()->getResult();
    $fieldsOne = $users->createQueryBuilder('u')->select('u.status', 'u.createdAt')->getQuery()->getOneOrNullResult();
    $scalar = $users->createQueryBuilder('u')->select('u.email')->getQuery()->getSingleScalarResult();
    $nullableScalar = $em->createQueryBuilder()->select('p.views')->from(Post::class, 'p')->getQuery()->getSingleScalarResult();
    $count = $users->createQueryBuilder('u')->select('COUNT(u.id)')->getQuery()->getSingleScalarResult();
    $counted = $users->createQueryBuilder('u')->select('COUNT(u.id)')->getQuery()->getResult();
    $joined = $users->createQueryBuilder('u')->leftJoin('u.posts', 'p')->addSelect('p')->getQuery()->getResult();
    $joinOnly = $users->createQueryBuilder('u')->join('u.posts', 'p')->getQuery()->getResult();
    $indexed = $users->createQueryBuilder('u', 'u.id')->getQuery()->getResult();
    $otherAlias = $em->createQueryBuilder()->select('x')->from(User::class, 'u')->getQuery()->getResult();
    $association = $em->createQueryBuilder()->select('p.author')->from(Post::class, 'p')->getQuery()->getResult();
    $unknownField = $em->createQueryBuilder()->select('p.nope')->from(Post::class, 'p')->getQuery()->getResult();
    $twoFroms = $em->createQueryBuilder()->select('u')->from(User::class, 'u')->from(Post::class, 'p')->getQuery()->getResult();
    $unknownBuilder = $given->getQuery()->getResult();
    $dql = $em->createQuery('SELECT u FROM App\Entity\User u')->getResult();
    $anyScalar = $em->createQuery('SELECT COUNT(u) FROM App\Entity\User u')->getSingleScalarResult();
    $withJoin = $em->createQuery('SELECT DISTINCT u FROM App\Entity\User u LEFT JOIN u.posts p WITH p.views > :views WHERE u.id = ?1')->getResult();
    $written = $em->createQuery('SELECT u.email, u.nickname AS nick, COUNT(u.id) AS total FROM App\Entity\User AS u GROUP BY u.email')->getResult();
    $hidden = $em->createQuery('SELECT u.email AS HIDDEN mail, u FROM App\Entity\User u')->getResult();
    $keyed = $em->createQuery('SELECT u FROM App\Entity\User u INDEX BY u.id')->getResult();
    $twoRoots = $em->createQuery('SELECT u FROM App\Entity\User u, App\Entity\Post p')->getResult();
    $updated = $em->createQuery('UPDATE App\Entity\User u SET u.email = :mail')->execute();
    $lostJoin = $em->createQuery('SELECT u FROM App\Entity\User u JOIN App\Entity\Lost l WITH l.id = u.id');
    $lostInside = $em->createQuery('SELECT u FROM App\Entity\User u WHERE u.id IN (SELECT l.id FROM App\Entity\Lost l)');
    $keyedByMail = $em->createQuery('SELECT u.email, u.id FROM App\Entity\User u INDEX BY u.email')->getResult();
    $keyedOne = $em->createQuery('SELECT u FROM App\Entity\User u INDEX BY u.id')->getOneOrNullResult();
    $keyedArrays = $em->createQuery('SELECT u FROM App\Entity\User u INDEX BY u.id')->getArrayResult();
    $mixed = $em->createQuery('SELECT u, COUNT(p.id) AS posts FROM App\Entity\User u LEFT JOIN u.posts p GROUP BY u.id')->getResult();
    $mixedArrays = $em->createQuery('SELECT u AS user, u.id FROM App\Entity\User u')->getArrayResult();
    $onlyHidden = $em->createQuery('SELECT u.email AS HIDDEN mail FROM App\Entity\User u')->getResult();
    $kind = $em->createQuery('SELECT u FROM App\Entity\User u WHERE u NOT INSTANCE OF App\Entity\Lost AND u INSTANCE OF (App\Entity\User)')->getResult();
    $member = $em->createQuery('SELECT u FROM App\Entity\User u WHERE :post MEMBER OF u.posts AND u.posts IS NOT EMPTY')->getResult();
    $objects = $em->createQuery('SELECT NEW App\Entity\Profile(u.id, u.email) FROM App\Entity\User u')->getResult();
    $lostObjects = $em->createQuery('SELECT NEW App\Entity\Lost(u.id) FROM App\Entity\User u')->getResult();
    $partial = $em->createQuery('SELECT PARTIAL u.{id, email} FROM App\Entity\User u')->getResult();
    $linkedField = $em->createQuery('SELECT p.title, u.email FROM App\Entity\User u LEFT JOIN u.posts p')->getResult();
    $computed = $em->createQuery('SELECT u.id + 1 AS next, MAX(u.id), CASE WHEN u.id > 1 THEN 1 ELSE 0 END AS big FROM App\Entity\User u')->getResult();
    $custom = $em->createQuery('SELECT ROUNDED(u.id) FROM App\Entity\User u')->getResult();
    $deleted = $em->createQuery('DELETE App\Entity\Lost l WHERE l.id = 1');
    $expr = $qb->expr()->eq('u.email', ':email');
    $andX = $qb->expr()->andX($expr, $qb->expr()->like('u.nickname', ':n'));
    $isNull = $qb->expr()->isNull('u.nickname');
    $where = $qb->where($andX);
    $passed = takesBuilder($qb);
}

function takesBuilder(QueryBuilder $qb): Query
{
    return $qb->getQuery();
}
