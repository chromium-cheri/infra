
declare global {
    interface Window { xsrfToken: XSRFTokenCache | null; }
}

// ObtainXSRFToken obtains a current XSRF token, for interacting
// with Weetbix APIs.
export async function ObtainXSRFToken(): Promise<string> {
    if (window.xsrfToken == null) {
        // Initialise with an expired token.
        window.xsrfToken = {
            token: "",
            expiry: new Date(0),
        }
    }
    const now = new Date()
    if (now <= window.xsrfToken.expiry) {
        // Token is still valid.
        return window.xsrfToken.token;
    }

    // Refresh the token.
    const r = await fetch(`/api/xsrfToken`);
    const response : XSRFToken = await r.json();

    // Let the token expire 3 hours from now. Actual validity
    // is 4 hours, so this leaves some margin.
    const expiry = new Date()
    expiry.setTime(expiry.getTime() + 3*60*60*1000)

    window.xsrfToken = {
        token: response.token,
        expiry: expiry,
    }

    return response.token
}

// An XSRF token as returned by the server.
interface XSRFToken {
    token: string;
}

interface XSRFTokenCache {
    token: string;
    expiry: Date;
}
