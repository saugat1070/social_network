create table users (
    id UUID  primary key default gen_random_uuid(),
    username text not null unique,
    email text not null unique,
    password_hash text not null,
    full_name text not null,
    created_at timestamp with time zone default now() not null
);

create table posts(
    id UUID  primary key default gen_random_uuid(),
    user_id UUID not null references users(id),
    body text not null check(length(body) between 1 and 280),
    created_at timestamp with time zone default now() not null
);

create index posts_user_id_idx on posts(user_id, id);
