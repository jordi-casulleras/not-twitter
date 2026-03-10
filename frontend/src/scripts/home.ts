  document.addEventListener('DOMContentLoaded', () => {
    const token = localStorage.getItem('token');
    if (!token) {
      window.location.href = '/';
      return;
    }

    const logoutBtn = document.getElementById('logout-btn');
    if(logoutBtn) {
      logoutBtn.addEventListener('click', () => {
        localStorage.removeItem('token');
        window.location.href = '/';
      });
    }

    // State
    let currentFeed: 'global' | 'following' = 'global';
    let currentCursor: string | null = null;
    let isLoading = false;
    let hasMore = true;

    // Elements
    const container = document.getElementById('tweets-container');
    const loadingSpinner = document.getElementById('loading-spinner');
    const trigger = document.getElementById('infinite-scroll-trigger');
    const tabGlobal = document.getElementById('tab-global');
    const tabFollowing = document.getElementById('tab-following');
    const tweetInput = document.getElementById('tweet-input') as HTMLTextAreaElement;
    const postBtn = document.getElementById('publish-tweet-btn') as HTMLButtonElement;

    const createTweetHtml = (tweet: any) => {
      const date = new Date(tweet.createdAt).toLocaleDateString('en-US', { month: 'short', day: 'numeric' });
      return `
        <div class="tweet-card animate-fade-in">
          <div class="tweet-header">
            <span class="tweet-author">${escapeHTML(tweet.username || 'User')}</span>
            <span class="tweet-handle">@${escapeHTML(tweet.username || 'user')} · ${date}</span>
          </div>
          <div class="tweet-content">${escapeHTML(tweet.content)}</div>
          <div class="tweet-actions">
            <button class="tweet-action-btn like-btn ${tweet.isLiked ? 'liked' : ''}" data-tweet-id="${tweet.id}" aria-label="Like">
              <svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <path d="M20.84 4.61a5.5 5.5 0 0 0-7.78 0L12 5.67l-1.06-1.06a5.5 5.5 0 0 0-7.78 7.78l1.06 1.06L12 21.23l7.78-7.78 1.06-1.06a5.5 5.5 0 0 0 0-7.78z"></path>
              </svg>
              <span class="like-count">${tweet.likesCount || 0}</span>
            </button>
          </div>
        </div>
      `;
    };

    const escapeHTML = (str: string) => {
      return str.replace(/[&<>'"]/g, 
        tag => ({
            '&': '&amp;',
            '<': '&lt;',
            '>': '&gt;',
            "'": '&#39;',
            '"': '&quot;'
          }[tag] || tag)
      );
    }

    const fetchTweets = async () => {
      if (isLoading || !hasMore) return;
      isLoading = true;
      if (loadingSpinner) loadingSpinner.style.display = 'block';

      try {
        const urlParams = new URLSearchParams();
        urlParams.append('limit', '10');
        if (currentCursor) {
          urlParams.append('cursor', currentCursor);
        }

        const endpoint = currentFeed === 'global' ? '/api/tweets' : '/api/tweets/following';
        const res = await fetch(`http://localhost:8080${endpoint}?${urlParams.toString()}`, {
          headers: { 'Authorization': `Bearer ${token}` }
        });
        
        if (!res.ok) throw new Error('Failed to fetch');
        
        const tweets = await res.json();
        
        if (!tweets || tweets.length === 0) {
          hasMore = false;
          if(!currentCursor && container) {
            container.innerHTML = '<p style="text-align:center; padding: 2rem; color: var(--text-secondary)">No tweets to show.</p>';
          }
        } else {
          currentCursor = tweets[tweets.length - 1].createdAt;
          
          tweets.forEach((tweet: any) => {
             const div = document.createElement('div');
             div.innerHTML = createTweetHtml(tweet);
             const card = div.firstElementChild;
             if(card) {
               // Add like logic
               const likeBtn = card.querySelector('.like-btn') as HTMLButtonElement | null;
               likeBtn?.addEventListener('click', async function(this: HTMLElement) {
                 const isCurrentlyLiked = this.classList.contains('liked');
                 const spanCount = this.querySelector('.like-count');
                 const tweetId = this.dataset.tweetId;
                 let count = parseInt(spanCount?.textContent || '0', 10);
                 
                 // Optimistic update
                 this.classList.toggle('liked');
                 if(isCurrentlyLiked) {
                    count = Math.max(0, count - 1);
                 } else {
                    count++;
                 }
                 if(spanCount) spanCount.textContent = count.toString();
                 
                 try {
                   const likeRes = await fetch(`http://localhost:8080/api/tweets/${tweetId}/like`, {
                     method: 'POST',
                     headers: { 'Authorization': `Bearer ${token}` }
                   });
                   if (!likeRes.ok) throw new Error('Like failed');
                 } catch(err) {
                   // Rollback on fail
                   this.classList.toggle('liked');
                   if(spanCount) spanCount.textContent = isCurrentlyLiked ? (count+1).toString() : (count-1).toString();
                 }
               });
               container?.appendChild(card);
             }
          });
        }

      } catch (err) {
        console.error('Error fetching tweets:', err);
      } finally {
        isLoading = false;
        if (loadingSpinner) loadingSpinner.style.display = 'none';
      }
    };

    const resetFeed = (feedType: 'global' | 'following') => {
      currentFeed = feedType;
      currentCursor = null;
      hasMore = true;
      if (container) container.innerHTML = '';
      
      if (feedType === 'global') {
        tabGlobal?.classList.add('active');
        tabFollowing?.classList.remove('active');
      } else {
        tabFollowing?.classList.add('active');
        tabGlobal?.classList.remove('active');
      }
      
      fetchTweets();
    };

    // Tab Listeners
    tabGlobal?.addEventListener('click', () => resetFeed('global'));
    tabFollowing?.addEventListener('click', () => resetFeed('following'));

    // Compose Tweet Logic
    if (tweetInput && postBtn) {
      tweetInput.addEventListener('input', () => {
        postBtn.disabled = tweetInput.value.trim().length === 0;
      });

      postBtn.addEventListener('click', async () => {
        const content = tweetInput.value.trim();
        if (!content) return;

        postBtn.disabled = true;
        postBtn.textContent = 'Posting...';

        try {
          const res = await fetch('http://localhost:8080/api/tweets', {
            method: 'POST',
            headers: { 
              'Content-Type': 'application/json',
              'Authorization': `Bearer ${token}` 
            },
            body: JSON.stringify({ content })
          });

          if (!res.ok) throw new Error('Failed to post');

          // Reset feed completely to see new tweet
          tweetInput.value = '';
          resetFeed(currentFeed);
        } catch(err) {
          console.error(err);
          alert('Failed to post tweet.');
        } finally {
          postBtn.textContent = 'Post';
          postBtn.disabled = tweetInput.value.trim().length === 0;
        }
      });
    }

    // Intersection Observer for Infinite Scroll
    if (trigger) {
      const observer = new IntersectionObserver((entries) => {
        if (entries[0].isIntersecting) {
          fetchTweets();
        }
      }, { rootMargin: '100px' });
      observer.observe(trigger);
    }
  });
