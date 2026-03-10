  // DOM Elements
  const loginModal = document.getElementById('login-modal');
  const registerModal = document.getElementById('register-modal');
  
  const openLoginBtn = document.getElementById('open-login-btn');
  const openRegisterBtn = document.getElementById('open-register-btn');
  
  const closeLoginBtn = document.getElementById('close-login-btn');
  const closeRegisterBtn = document.getElementById('close-register-btn');

  // Forms
  const loginForm = document.getElementById('login-form');
  const registerForm = document.getElementById('register-form');
  
  // Handlers to open/close modals
  if(openLoginBtn) openLoginBtn.addEventListener('click', () => loginModal?.classList.add('active'));
  if(closeLoginBtn) closeLoginBtn.addEventListener('click', () => loginModal?.classList.remove('active'));
  
  if(openRegisterBtn) openRegisterBtn.addEventListener('click', () => registerModal?.classList.add('active'));
  if(closeRegisterBtn) closeRegisterBtn.addEventListener('click', () => registerModal?.classList.remove('active'));

  // Logic to close modal when clicking outside contents
  [loginModal, registerModal].forEach(modal => {
    modal?.addEventListener('click', (e) => {
      if (e.target === modal) {
        modal.classList.remove('active');
      }
    });
  });

  // Check if token exists on load, redirect to home if logged in
  document.addEventListener('DOMContentLoaded', () => {
    const token = localStorage.getItem('token');
    if(token) {
      window.location.href = '/home';
    }
  });

  // Handle Login 
  loginForm?.addEventListener('submit', async (e) => {
    e.preventDefault();
    const email = document.getElementById('login-email') as HTMLInputElement;
    const password = document.getElementById('login-password') as HTMLInputElement;
    const errorEl = document.getElementById('login-error');
    const submitBtn = loginForm.querySelector('button[type="submit"]') as HTMLButtonElement;

    if(!email || !password || !errorEl) return;
    
    errorEl.style.display = 'none';
    if(submitBtn) {
      submitBtn.disabled = true;
      submitBtn.textContent = 'Logging in...';
    }

    try {
      const res = await fetch('http://localhost:8080/api/login', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email: email.value, password: password.value })
      });

      const data = await res.json();
      
      if (!res.ok) {
        throw new Error(data.error || 'Login failed');
      }

      // Success!
      localStorage.setItem('token', data.token);
      window.location.href = '/home';
    } catch (err: any) {
      errorEl.textContent = err.message;
      errorEl.style.display = 'block';
    } finally {
      if(submitBtn) {
        submitBtn.disabled = false;
        submitBtn.textContent = 'Log In';
      }
    }
  });

  // Handle Register
  registerForm?.addEventListener('submit', async (e) => {
    e.preventDefault();
    const username = document.getElementById('register-username') as HTMLInputElement;
    const email = document.getElementById('register-email') as HTMLInputElement;
    const password = document.getElementById('register-password') as HTMLInputElement;
    const errorEl = document.getElementById('register-error');
    const submitBtn = registerForm.querySelector('button[type="submit"]') as HTMLButtonElement;

    if(!username || !email || !password || !errorEl) return;
    
    errorEl.style.display = 'none';
    if(submitBtn) {
      submitBtn.disabled = true;
      submitBtn.textContent = 'Creating account...';
    }

    try {
      const res = await fetch('http://localhost:8080/api/register', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ 
          username: username.value, 
          email: email.value, 
          password: password.value 
        })
      });

      const data = await res.json();
      
      if (!res.ok) {
        throw new Error(data.error || 'Registration failed');
      }

      // Auto-login after successful registration
      const loginRes = await fetch('http://localhost:8080/api/login', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email: email.value, password: password.value })
      });

      if (loginRes.ok) {
        const loginData = await loginRes.json();
        localStorage.setItem('token', loginData.token);
        window.location.href = '/home';
      } else {
        // Fallback to manual login
        registerModal?.classList.remove('active');
        loginModal?.classList.add('active');
      }
    } catch (err: any) {
      errorEl.textContent = err.message;
      errorEl.style.display = 'block';
    } finally {
      if(submitBtn) {
        submitBtn.disabled = false;
        submitBtn.textContent = 'Sign Up';
      }
    }
  });
