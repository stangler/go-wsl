import { useForm, Link } from '@inertiajs/react';

export default function Create() {
    const { data, setData, post, processing, errors, transform } = useForm({
        title: '',
        body: '',
        published_at: '',
    });

    // datetime-local の値（例: 2026-12-06T09:22）はタイムゾーンが無いため、
    // 送る前に UTC の ISO 形式（...Z）へ変換する。空のときは項目ごと送らない。
    transform((formData) => {
        const { published_at, ...rest } = formData;
        return published_at ? { ...rest, published_at: new Date(published_at).toISOString() } : rest;
    });

    const submit = (e: React.FormEvent) => {
        e.preventDefault();
        post('/articles');
    };

    return (
        <div>
            <h1>記事作成</h1>
            <form onSubmit={submit}>
                <div>
                    <label htmlFor="title">タイトル</label>
                    <input
                        id="title"
                        type="text"
                        value={data.title}
                        onChange={(e) => setData('title', e.target.value)}
                    />
                    {errors.title && <p>{errors.title}</p>}
                </div>
                <div>
                    <label htmlFor="body">本文</label>
                    <textarea id="body" rows={6} value={data.body} onChange={(e) => setData('body', e.target.value)} />
                    {errors.body && <p>{errors.body}</p>}
                </div>
                <div>
                    <label htmlFor="published_at">公開日時</label>
                    <input
                        id="published_at"
                        type="datetime-local"
                        value={data.published_at}
                        onChange={(e) => setData('published_at', e.target.value)}
                    />
                    {errors.published_at && <p>{errors.published_at}</p>}
                </div>
                <button type="submit" disabled={processing}>
                    保存する
                </button>
            </form>
            <p>
                <Link href="/articles">一覧へ戻る</Link>
            </p>
        </div>
    );
}
