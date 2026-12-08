document.querySelectorAll('.toast').forEach(el => {
    const toast = new bootstrap.Toast(el, {
        delay: 4000
    });    
    toast.show();
});
