<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Tests\Phase5;

use Illuminate\Database\Eloquent\Model;
use PHPUnit\Framework\Attributes\Test;
use SoftwareCompiler\SraLaravel\Facade\AuthzHooks;
use SoftwareCompiler\SraLaravel\GrantSources\RoleGrantSource;
use SoftwareCompiler\SraLaravel\SraAuthorizer;
use SoftwareCompiler\SraLaravel\Tests\Support\TestUser;
use SoftwareCompiler\SraLaravel\Tests\TestCase;

/**
 * The no-hook role source — the path taken when a host configures neither
 * AuthzHooks::userRoles nor a userRoles callback.
 *
 * WHY THIS FILE EXISTS SEPARATELY FROM VisibleFieldsTest
 * ---------------------------------------------------
 * VisibleFieldsTest injects a userRoles closure into every case, because that is
 * the shape the generated apps and the HTTP acceptance use. That left the
 * default branch with no coverage at all, and the default branch was broken: it
 * guarded on `property_exists($user, 'roles')`, which is a different question
 * from "does this subject have roles". An Eloquent model holds its columns in an
 * internal array and serves them through __get, so property_exists is false for
 * every column — the probe reported "no roles" for subjects that plainly had
 * them, and visibleFields dropped every readable_by field for every reader.
 *
 * That failure mode is the dangerous one. Compiling succeeded, the gates were
 * green, and the HTTP acceptance passed, because the acceptance supplies the
 * hook and therefore never entered this branch. A subject with no roles and a
 * subject whose roles could not be read produced the same response, so the bug
 * presented as "the field does not display" — a compiler bug, investigated in
 * CapIR / DP / the templates, nowhere near the runtime that caused it.
 *
 * So every case here constructs the authorizer WITHOUT a closure. If a change
 * makes the default branch unreachable, or re-breaks the probe, these fail.
 */
final class DefaultRoleSourceTest extends TestCase
{
    private const CUSTOMER_AUTHZ = [
        'ssn' => ['finance'],
        'cost_price' => ['finance', 'gm'],
    ];

    private const CUSTOMER_FIELDS = ['id', 'name', 'tier', 'ssn', 'cost_price'];

    /**
     * No `userRoles` argument anywhere in this file. That is the point: the
     * default branch is the subject under test, and a closure here would make
     * every case below pass without executing it.
     */
    private function authorizer(): SraAuthorizer
    {
        return new SraAuthorizer;
    }

    /**
     * The regression itself. A subject whose roles are an Eloquent column sees
     * exactly what a subject with the same roles as a declared property sees.
     */
    #[Test]
    public function roles_held_in_an_eloquent_attribute_are_honoured(): void
    {
        $finance = EloquentSubject::withRoles(['finance']);

        $visible = $this->authorizer()->visibleFields(
            $finance,
            self::CUSTOMER_FIELDS,
            self::CUSTOMER_AUTHZ,
        );

        $this->assertSame(self::CUSTOMER_FIELDS, $visible);
    }

    /**
     * The same subject with no `roles` in $fillable and no $casts — the shape
     * the generated User model actually has. Guards against a "fix" that only
     * works once the host has been persuaded to declare the column mass
     * assignable, which is not this library's business to require.
     */
    #[Test]
    public function an_undeclared_eloquent_attribute_is_still_read(): void
    {
        $subject = new EloquentSubject;
        $subject->setRawAttributes(['id' => 'u_finance', 'roles' => ['finance']], true);

        $this->assertContains(
            'ssn',
            $this->authorizer()->visibleFields($subject, self::CUSTOMER_FIELDS, self::CUSTOMER_AUTHZ),
        );
    }

    /**
     * Roles as a JSON column, the other ordinary storage shape.
     */
    #[Test]
    public function roles_held_as_a_cast_json_column_are_honoured(): void
    {
        $subject = new CastSubject;
        $subject->setRawAttributes(['id' => 'u_gm', 'roles' => '["gm"]'], true);

        $visible = $this->authorizer()->visibleFields(
            $subject,
            self::CUSTOMER_FIELDS,
            self::CUSTOMER_AUTHZ,
        );

        $this->assertSame(['id', 'name', 'tier', 'cost_price'], $visible);
    }

    /**
     * Fail-closed is the right direction and it must survive the fix: a subject
     * the library cannot identify must not be handed a restricted field. This
     * is the case a "default to allow" or "default to the property probe" fix
     * gets wrong in the dangerous direction, and it is why the fix reads the
     * attribute rather than inventing a permissive fallback.
     */
    #[Test]
    public function an_unidentifiable_subject_still_sees_no_restricted_field(): void
    {
        foreach ([null, 'not-an-object', 42, new \stdClass] as $unidentifiable) {
            $visible = $this->authorizer()->visibleFields(
                $unidentifiable,
                self::CUSTOMER_FIELDS,
                self::CUSTOMER_AUTHZ,
            );

            $this->assertSame(
                ['id', 'name', 'tier'],
                $visible,
                'a subject with no readable roles must lose exactly the restricted fields',
            );
        }
    }

    /**
     * A subject that exists and genuinely holds no roles is a different case
     * from one that cannot be read, and both deny. Asserted separately so a
     * change that collapses "no roles" into an error is visible.
     */
    #[Test]
    public function a_subject_with_an_empty_role_attribute_sees_no_restricted_field(): void
    {
        $subject = new EloquentSubject;
        $subject->setRawAttributes(['id' => 'u_nobody', 'roles' => []], true);

        $this->assertSame(
            ['id', 'name', 'tier'],
            $this->authorizer()->visibleFields($subject, self::CUSTOMER_FIELDS, self::CUSTOMER_AUTHZ),
        );
    }

    /**
     * The declared-property subject the original probe was written for must keep
     * working. A fix that only understood Eloquent would silently narrow the
     * supported subject shapes.
     */
    #[Test]
    public function roles_held_in_a_declared_property_are_still_honoured(): void
    {
        $visible = $this->authorizer()->visibleFields(
            new TestUser('u_finance', roles: ['finance']),
            self::CUSTOMER_FIELDS,
            self::CUSTOMER_AUTHZ,
        );

        $this->assertSame(self::CUSTOMER_FIELDS, $visible);
    }

    /**
     * A single role stored as a scalar string rather than a list — the shape
     * the HTTP acceptance's subject table uses (`role` varchar).
     */
    #[Test]
    public function a_single_role_stored_as_a_scalar_is_honoured(): void
    {
        $subject = new EloquentSubject;
        $subject->setRawAttributes(['id' => 'u_finance', 'roles' => 'finance'], true);

        $this->assertSame(
            self::CUSTOMER_FIELDS,
            $this->authorizer()->visibleFields($subject, self::CUSTOMER_FIELDS, self::CUSTOMER_AUTHZ),
        );
    }

    /**
     * The two axes must agree, because that is the whole reason the field axis
     * shares this source. The same Eloquent subject is granted a record-level
     * L1 ability and a restricted field: if the probe answered differently on
     * the two paths, a subject could hold a readable_by role and still be
     * refused the field, or worse, be refused the record while seeing the field.
     *
     * This is the case that makes the fix a single shared reader rather than a
     * second implementation inside SraAuthorizer: two copies of this probe would
     * drift, and the drift would only show up per-host.
     */
    #[Test]
    public function the_field_axis_and_the_l1_record_axis_agree_about_the_subject(): void
    {
        $subject = EloquentSubject::withRoles(['finance']);

        $l1 = new RoleGrantSource(roleAbilities: ['finance' => ['read' => true]]);
        $authz = new SraAuthorizer(grantSources: [$l1]);

        $this->assertTrue(
            $authz->check($subject, 'read', new \stdClass),
            'L1 must see the role held in the attribute',
        );
        $this->assertSame(
            self::CUSTOMER_FIELDS,
            $authz->visibleFields($subject, self::CUSTOMER_FIELDS, self::CUSTOMER_AUTHZ),
            'the field axis must see the same role',
        );
    }

    /**
     * The same agreement one layer up. AuthzCompiler always injects a
     * userRoles closure into the authorizer, but that closure delegates to
     * AuthzHooks, and AuthzHooks is where a host that configures no hook lands.
     * Testing only the authorizer would have left this probe untested — and it
     * carried the identical defect.
     */
    #[Test]
    public function the_facade_hook_agrees_with_the_authorizer_about_the_subject(): void
    {
        $subject = EloquentSubject::withRoles(['finance']);

        $hooks = new AuthzHooks;

        $this->assertSame(['finance'], $hooks->userRoles($subject));
        $this->assertSame(
            self::CUSTOMER_FIELDS,
            $this->authorizer()->visibleFields($subject, self::CUSTOMER_FIELDS, self::CUSTOMER_AUTHZ),
        );
    }

    /**
     * A configured hook still wins over the default, and still wins for a
     * subject the default could also read. Otherwise the fix would have
     * overridden hosts that had deliberately answered the question themselves.
     */
    #[Test]
    public function a_configured_hook_overrides_the_default_source(): void
    {
        // The subject's own attribute says finance; the hook says sales. The
        // hook is the host's explicit answer and must be the one used.
        $subject = EloquentSubject::withRoles(['finance']);
        $authz = new SraAuthorizer(userRoles: fn (mixed $u) => ['sales']);

        $this->assertSame(
            ['id', 'name', 'tier'],
            $authz->visibleFields($subject, self::CUSTOMER_FIELDS, self::CUSTOMER_AUTHZ),
        );
    }

    /**
     * Role values arrive as strings so a non-string column value cannot make
     * array_flip's key comparison miss. Without this, an integer role code
     * would deny a field the declaration grants.
     */
    #[Test]
    public function non_string_role_values_are_normalised_to_strings(): void
    {
        $subject = new EloquentSubject;
        $subject->setRawAttributes(['id' => 'u_numeric', 'roles' => [7]], true);

        $this->assertSame(
            self::CUSTOMER_FIELDS,
            $this->authorizer()->visibleFields($subject, self::CUSTOMER_FIELDS, ['ssn' => ['7']]),
        );
    }
}

/** The generated-app shape: a role column, not mass assignable, no casts. */
final class EloquentSubject extends Model
{
    protected $table = 'subjects';

    public $timestamps = false;

    protected $guarded = [];

    /** @param  list<string>  $roles */
    public static function withRoles(array $roles): self
    {
        $subject = new self;
        $subject->setRawAttributes(['id' => 'u_'.($roles[0] ?? 'none'), 'roles' => $roles], true);

        return $subject;
    }
}

/** The other ordinary storage shape: roles as a JSON column. */
final class CastSubject extends Model
{
    protected $table = 'subjects';

    public $timestamps = false;

    protected $guarded = [];

    protected $casts = ['roles' => 'array'];
}
