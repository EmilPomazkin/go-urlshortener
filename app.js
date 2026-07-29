const form = document.getElementById('shortenForm');
const urlInput = document.getElementById('url');
const fieldRow = document.getElementById('fieldRow');
const submitBtn = document.getElementById('submitBtn');
const errorMsg = document.getElementById('errorMsg');
const result = document.getElementById('result');
const shortenedUrl = document.getElementById('shortenedUrl');
const copyBtn = document.getElementById('copyBtn');

let currentLink = '';

function showError(text) {
    errorMsg.textContent = text;
    errorMsg.classList.add('is-visible');
    fieldRow.classList.add('is-error');
    result.classList.remove('is-visible');
}

function clearError() {
    errorMsg.textContent = '';
    errorMsg.classList.remove('is-visible');
    fieldRow.classList.remove('is-error');
}

function showResult(link) {
    currentLink = link;
    shortenedUrl.href = link;
    shortenedUrl.textContent = link;
    result.classList.add('is-visible');
    copyBtn.textContent = 'Copy';
}

function setLoading(loading) {
    submitBtn.disabled = loading;
    submitBtn.textContent = loading ? 'One sec…' : 'Shorten';
}

urlInput.addEventListener('input', clearError);

copyBtn.addEventListener('click', async () => {
    if (!currentLink) return;
    try {
        await navigator.clipboard.writeText(currentLink);
        copyBtn.textContent = 'Copied';
        setTimeout(() => { copyBtn.textContent = 'Copy'; }, 1800);
    } catch {
        copyBtn.textContent = 'Nope';
        setTimeout(() => { copyBtn.textContent = 'Copy'; }, 1800);
    }
});

form.addEventListener('submit', async (event) => {
    event.preventDefault();
    clearError();

    const url = urlInput.value.trim();
    if (!url) {
        showError('Paste a URL first.');
        urlInput.focus();
        return;
    }

    setLoading(true);

    try {
        const response = await fetch('http://localhost:9090/', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ url }),
        });

        if (!response.ok) {
            let message = 'Something went wrong on the server.';
            try {
                const data = await response.json();
                if (data.error) message = data.error;
            } catch { /* response wasn't json */ }
            throw new Error(message);
        }

        const link = await response.text();
        showResult(link.trim());
    } catch (err) {
        const message = err.message === 'Failed to fetch'
            ? "Can't reach the server. Is it running on :9090?"
            : err.message;
        showError(message);
    } finally {
        setLoading(false);
    }
});
