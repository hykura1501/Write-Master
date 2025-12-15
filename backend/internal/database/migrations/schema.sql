-- Database Schema for English DatPMT Crawler
-- PostgreSQL

-- Categories table (20 categories from website)
CREATE TABLE IF NOT EXISTS categories (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE,
    slug VARCHAR(255) NOT NULL UNIQUE,
    description TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Levels table
CREATE TABLE IF NOT EXISTS levels (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) NOT NULL UNIQUE,
    slug VARCHAR(50) NOT NULL UNIQUE,
    order_index INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Writing types table (email, essay, letter, etc.)
CREATE TABLE IF NOT EXISTS writing_types (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE,
    slug VARCHAR(100) NOT NULL UNIQUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Writings table (regular writing exercises)
CREATE TABLE IF NOT EXISTS writings (
    id INTEGER PRIMARY KEY, -- Using original ID from website
    title VARCHAR(500) NOT NULL,
    paragraph TEXT NOT NULL,
    category_id INTEGER REFERENCES categories(id),
    level_id INTEGER REFERENCES levels(id),
    type_id INTEGER REFERENCES writing_types(id),
    status VARCHAR(50), -- new, not_started, in_progress, completed
    attempt_count INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    crawled_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- IELTS Writings table
CREATE TABLE IF NOT EXISTS ielts_writings (
    id INTEGER PRIMARY KEY, -- Using original ID from website
    title VARCHAR(500) NOT NULL,
    paragraph TEXT NOT NULL,
    category_id INTEGER REFERENCES categories(id),
    level_id INTEGER REFERENCES levels(id),
    type_id INTEGER REFERENCES writing_types(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    crawled_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Sentences table
CREATE TABLE IF NOT EXISTS sentences (
    id INTEGER PRIMARY KEY, -- Using original ID from website
    text TEXT NOT NULL,
    category_id INTEGER REFERENCES categories(id),
    level_id INTEGER REFERENCES levels(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    crawled_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Vocabularies table (shared vocabulary across all content types)
CREATE TABLE IF NOT EXISTS vocabularies (
    id INTEGER PRIMARY KEY, -- Using original ID from website
    keyword VARCHAR(255) NOT NULL,
    type VARCHAR(50), -- Word, Noun phrase, Verb phrase, etc.
    meaning TEXT,
    pronunciation VARCHAR(255),
    example TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(keyword, type) -- Prevent duplicate vocab entries
);

-- Writing segments table (for sentence-by-sentence breakdown)
CREATE TABLE IF NOT EXISTS writing_segments (
    id SERIAL PRIMARY KEY,
    writing_id INTEGER NOT NULL,
    segment_text TEXT NOT NULL,
    segment_order INTEGER NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (writing_id) REFERENCES writings(id) ON DELETE CASCADE
);

-- IELTS Writing segments table
CREATE TABLE IF NOT EXISTS ielts_writing_segments (
    id SERIAL PRIMARY KEY,
    ielts_writing_id INTEGER NOT NULL,
    segment_text TEXT NOT NULL,
    segment_order INTEGER NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (ielts_writing_id) REFERENCES ielts_writings(id) ON DELETE CASCADE
);

-- Writing-Vocabulary junction table
CREATE TABLE IF NOT EXISTS writing_vocabs (
    id SERIAL PRIMARY KEY,
    writing_id INTEGER NOT NULL,
    vocab_id INTEGER NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (writing_id) REFERENCES writings(id) ON DELETE CASCADE,
    FOREIGN KEY (vocab_id) REFERENCES vocabularies(id) ON DELETE CASCADE,
    UNIQUE(writing_id, vocab_id)
);

-- IELTS Writing-Vocabulary junction table
CREATE TABLE IF NOT EXISTS ielts_writing_vocabs (
    id SERIAL PRIMARY KEY,
    ielts_writing_id INTEGER NOT NULL,
    vocab_id INTEGER NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (ielts_writing_id) REFERENCES ielts_writings(id) ON DELETE CASCADE,
    FOREIGN KEY (vocab_id) REFERENCES vocabularies(id) ON DELETE CASCADE,
    UNIQUE(ielts_writing_id, vocab_id)
);

-- Indexes for performance
CREATE INDEX IF NOT EXISTS idx_writings_category ON writings(category_id);
CREATE INDEX IF NOT EXISTS idx_writings_level ON writings(level_id);
CREATE INDEX IF NOT EXISTS idx_writings_type ON writings(type_id);
CREATE INDEX IF NOT EXISTS idx_ielts_writings_category ON ielts_writings(category_id);
CREATE INDEX IF NOT EXISTS idx_ielts_writings_level ON ielts_writings(level_id);
CREATE INDEX IF NOT EXISTS idx_sentences_category ON sentences(category_id);
CREATE INDEX IF NOT EXISTS idx_sentences_level ON sentences(level_id);
CREATE INDEX IF NOT EXISTS idx_vocabularies_keyword ON vocabularies(keyword);

-- Insert default categories (20 categories from website)
INSERT INTO categories (name, slug) VALUES
    ('Personal & Communication', 'personal-communication'),
    ('Everyday Life', 'everyday-life'),
    ('Transportation & Travel', 'transportation-travel'),
    ('School & Education', 'school-education'),
    ('Work & Business', 'work-business'),
    ('Public Services', 'public-services'),
    ('Health & Medicine', 'health-medicine'),
    ('Shopping & Money', 'shopping-money'),
    ('Food & Drink', 'food-drink'),
    ('Entertainment & Leisure', 'entertainment-leisure'),
    ('Nature & Environment', 'nature-environment'),
    ('Science & Technology', 'science-technology'),
    ('Culture & Society', 'culture-society'),
    ('Government & Politics', 'government-politics'),
    ('History & Geography', 'history-geography'),
    ('Sports & Fitness', 'sports-fitness'),
    ('Arts & Literature', 'arts-literature'),
    ('Religion & Spirituality', 'religion-spirituality'),
    ('Law & Justice', 'law-justice'),
    ('Philosophy & Ethics', 'philosophy-ethics')
ON CONFLICT (slug) DO NOTHING;

-- Insert default levels
INSERT INTO levels (name, slug, order_index) VALUES
    ('Beginner', 'beginner', 1),
    ('Intermediate', 'intermediate', 2),
    ('Advanced', 'advanced', 3)
ON CONFLICT (slug) DO NOTHING;

-- Insert default writing types
-- Writing types
INSERT INTO writing_types (name, slug) VALUES
    ('Email', 'email'),
    ('Essay', 'essay'),
    ('Report', 'report'),
    ('Article', 'article'),
    ('Diary', 'diary'),
    ('Story', 'story')
ON CONFLICT (slug) DO NOTHING;

-- IELTS Writing task types
INSERT INTO writing_types (name, slug) VALUES
    ('Task 1', 'task1'),
    ('Task 2', 'task2')
ON CONFLICT (slug) DO NOTHING;

-- Users table for authentication
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    name VARCHAR(255),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Refresh tokens table
CREATE TABLE IF NOT EXISTS refresh_tokens (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token VARCHAR(500) NOT NULL UNIQUE,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Indexes for users and refresh_tokens tables
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_user_id ON refresh_tokens(user_id);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_token ON refresh_tokens(token);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_expires_at ON refresh_tokens(expires_at);

